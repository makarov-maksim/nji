package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"lp.ag-media.ru/internal/repository"
	"lp.ag-media.ru/internal/service"
)

// PublicAnalyticsHandler handles public (no auth) analytics endpoints.
type PublicAnalyticsHandler struct {
	svc *service.AnalyticsService
}

// NewPublicAnalyticsHandler creates a new PublicAnalyticsHandler.
func NewPublicAnalyticsHandler(svc *service.AnalyticsService) *PublicAnalyticsHandler {
	return &PublicAnalyticsHandler{svc: svc}
}

// extractClientIP extracts the real client IP from the request, checking
// X-Real-IP, X-Forwarded-For, and finally RemoteAddr.
func extractClientIP(r *http.Request) string {
	ip := r.Header.Get("X-Real-IP")
	if ip == "" {
		ip = r.Header.Get("X-Forwarded-For")
		if ip != "" {
			// Take the first IP from the comma-separated list.
			ip = strings.TrimSpace(strings.Split(ip, ",")[0])
		}
	}
	if ip == "" {
		ip, _, _ = net.SplitHostPort(r.RemoteAddr)
	}
	return ip
}

// IngestEvents handles POST /api/v1/public/analytics/events.
func (h *PublicAnalyticsHandler) IngestEvents(w http.ResponseWriter, r *http.Request) {
	var req service.IngestEventsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}

	ip := extractClientIP(r)
	userAgent := r.UserAgent()

	if err := h.svc.IngestEvents(r.Context(), req, ip, userAgent); err != nil {
		if strings.Contains(err.Error(), "is required") {
			respondError(w, http.StatusBadRequest, "validation_error", err.Error())
			return
		}
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		slog.Error("failed to ingest analytics events", "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to ingest events")
		return
	}

	respondJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

// SessionSignal handles POST /api/v1/public/analytics/session.
func (h *PublicAnalyticsHandler) SessionSignal(w http.ResponseWriter, r *http.Request) {
	var req service.SessionSignalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}

	ip := extractClientIP(r)
	userAgent := r.UserAgent()

	if err := h.svc.HandleSessionSignal(r.Context(), req, ip, userAgent); err != nil {
		if strings.Contains(err.Error(), "is required") {
			respondError(w, http.StatusBadRequest, "validation_error", err.Error())
			return
		}
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		if strings.Contains(err.Error(), "unknown session action") {
			respondError(w, http.StatusBadRequest, "validation_error", err.Error())
			return
		}
		slog.Error("failed to handle session signal", "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to handle session signal")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// AnalyticsHandler handles authenticated analytics management endpoints.
type AnalyticsHandler struct {
	svc *service.AnalyticsService
}

// NewAnalyticsHandler creates a new AnalyticsHandler.
func NewAnalyticsHandler(svc *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{svc: svc}
}

// Routes returns a chi.Router with all authenticated analytics routes.
func (h *AnalyticsHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/overview", h.Overview)
	r.Get("/sessions", h.ListSessions)
	r.Get("/sessions/{sessionID}", h.GetSession)
	r.Get("/sections", h.Sections)
	r.Get("/export", h.Export)
	r.Post("/aggregate", h.Aggregate)
	return r
}

// Overview handles GET /api/v1/projects/{projectID}/analytics/overview.
func (h *AnalyticsHandler) Overview(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")

	dateFrom, err := parseDateParam(r.URL.Query().Get("date_from"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	dateTo, err := parseDateParam(r.URL.Query().Get("date_to"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	overview, err := h.svc.GetOverview(r.Context(), projectID, dateFrom, dateTo)
	if err != nil {
		slog.Error("failed to get analytics overview", "error", err, "projectID", projectID)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to get analytics overview")
		return
	}

	respondJSON(w, http.StatusOK, overview)
}

// ListSessions handles GET /api/v1/projects/{projectID}/analytics/sessions.
func (h *AnalyticsHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")

	page := 1
	perPage := 20

	if v := r.URL.Query().Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			page = p
		}
	}
	if v := r.URL.Query().Get("per_page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			perPage = p
		}
	}

	dateFrom, err := parseDateParam(r.URL.Query().Get("date_from"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	dateTo, err := parseDateParam(r.URL.Query().Get("date_to"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	filter := repository.AnalyticsFilter{
		DateFrom: dateFrom,
		DateTo:   dateTo,
	}

	// Parse optional boolean filters.
	if v := r.URL.Query().Get("is_bounce"); v != "" {
		b := v == "true" || v == "1"
		filter.IsBounce = &b
	}
	if v := r.URL.Query().Get("has_conversion"); v != "" {
		b := v == "true" || v == "1"
		filter.HasConversion = &b
	}

	sessions, total, err := h.svc.ListSessions(r.Context(), projectID, filter, page, perPage)
	if err != nil {
		slog.Error("failed to list analytics sessions", "error", err, "projectID", projectID)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to list sessions")
		return
	}

	respondList(w, sessions, total, page, perPage)
}

// GetSession handles GET /api/v1/projects/{projectID}/analytics/sessions/{sessionID}.
func (h *AnalyticsHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "sessionID")

	session, events, err := h.svc.GetSession(r.Context(), sessionID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", "session not found")
			return
		}
		slog.Error("failed to get analytics session", "error", err, "sessionID", sessionID)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to get session")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"session": session,
		"events":  events,
	})
}

// Sections handles GET /api/v1/projects/{projectID}/analytics/sections.
func (h *AnalyticsHandler) Sections(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")

	dateFrom, err := parseDateParam(r.URL.Query().Get("date_from"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	dateTo, err := parseDateParam(r.URL.Query().Get("date_to"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	sections, err := h.svc.GetSectionAnalytics(r.Context(), projectID, dateFrom, dateTo)
	if err != nil {
		slog.Error("failed to get section analytics", "error", err, "projectID", projectID)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to get section analytics")
		return
	}

	respondJSON(w, http.StatusOK, sections)
}

// Export handles GET /api/v1/projects/{projectID}/analytics/export.
func (h *AnalyticsHandler) Export(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")

	dateFrom, err := parseDateParam(r.URL.Query().Get("date_from"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	dateTo, err := parseDateParam(r.URL.Query().Get("date_to"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	export, err := h.svc.GetExport(r.Context(), projectID, dateFrom, dateTo)
	if err != nil {
		slog.Error("failed to export analytics", "error", err, "projectID", projectID)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to export analytics")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=analytics_%s.json", projectID))
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(export)
}

// aggregateRequest holds the body for the POST /aggregate endpoint.
type aggregateRequest struct {
	DateFrom string `json:"date_from"`
	DateTo   string `json:"date_to"`
}

// Aggregate handles POST /api/v1/projects/{projectID}/analytics/aggregate.
func (h *AnalyticsHandler) Aggregate(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")

	var req aggregateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}

	dateFrom, err := time.Parse("2006-01-02", req.DateFrom)
	if err != nil {
		respondError(w, http.StatusBadRequest, "validation_error", "date_from must be in YYYY-MM-DD format")
		return
	}
	dateTo, err := time.Parse("2006-01-02", req.DateTo)
	if err != nil {
		respondError(w, http.StatusBadRequest, "validation_error", "date_to must be in YYYY-MM-DD format")
		return
	}

	if dateTo.Before(dateFrom) {
		respondError(w, http.StatusBadRequest, "validation_error", "date_to must not be before date_from")
		return
	}

	if err := h.svc.RunAggregation(r.Context(), projectID, dateFrom, dateTo); err != nil {
		slog.Error("failed to run aggregation", "error", err, "projectID", projectID)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to run aggregation")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "aggregation_complete"})
}
