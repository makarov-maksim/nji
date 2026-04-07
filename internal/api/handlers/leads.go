package handlers

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"lp.ag-media.ru/internal/service"
)

// PublicLeadHandler handles public (no auth) lead submission.
type PublicLeadHandler struct {
	svc *service.LeadService
}

// NewPublicLeadHandler creates a new PublicLeadHandler.
func NewPublicLeadHandler(svc *service.LeadService) *PublicLeadHandler {
	return &PublicLeadHandler{svc: svc}
}

// Submit handles POST /api/v1/public/leads.
func (h *PublicLeadHandler) Submit(w http.ResponseWriter, r *http.Request) {
	var req service.SubmitLeadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}

	// Extract IP address.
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

	userAgent := r.UserAgent()

	lead, err := h.svc.Submit(r.Context(), req, ip, userAgent)
	if err != nil {
		if strings.Contains(err.Error(), "is required") ||
			strings.Contains(err.Error(), "must be") ||
			strings.Contains(err.Error(), "valid JSON") {
			respondError(w, http.StatusBadRequest, "validation_error", err.Error())
			return
		}
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		slog.Error("failed to submit lead", "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to submit lead")
		return
	}

	respondJSON(w, http.StatusCreated, lead)
}

// LeadHandler handles authenticated lead management endpoints.
type LeadHandler struct {
	svc *service.LeadService
}

// NewLeadHandler creates a new LeadHandler.
func NewLeadHandler(svc *service.LeadService) *LeadHandler {
	return &LeadHandler{svc: svc}
}

// Routes returns a chi.Router with all admin lead routes.
func (h *LeadHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Get("/count", h.Count)
	r.Get("/export", h.Export)
	r.Get("/{leadID}", h.Get)
	r.Delete("/{leadID}", h.Delete)
	return r
}

// parseDateParam parses a date query parameter in RFC3339 or YYYY-MM-DD format.
func parseDateParam(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	// Try RFC3339 first.
	t, err := time.Parse(time.RFC3339, value)
	if err == nil {
		return &t, nil
	}
	// Try YYYY-MM-DD.
	t, err = time.Parse("2006-01-02", value)
	if err != nil {
		return nil, fmt.Errorf("invalid date format: %s", value)
	}
	return &t, nil
}

// List handles GET /api/v1/projects/{projectID}/leads.
func (h *LeadHandler) List(w http.ResponseWriter, r *http.Request) {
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

	leads, total, err := h.svc.List(r.Context(), projectID, dateFrom, dateTo, page, perPage)
	if err != nil {
		slog.Error("failed to list leads", "error", err, "projectID", projectID)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to list leads")
		return
	}

	respondList(w, leads, total, page, perPage)
}

// Get handles GET /api/v1/projects/{projectID}/leads/{leadID}.
func (h *LeadHandler) Get(w http.ResponseWriter, r *http.Request) {
	leadID := chi.URLParam(r, "leadID")

	lead, err := h.svc.Get(r.Context(), leadID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", "lead not found")
			return
		}
		slog.Error("failed to get lead", "error", err, "id", leadID)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to get lead")
		return
	}

	respondJSON(w, http.StatusOK, lead)
}

// Delete handles DELETE /api/v1/projects/{projectID}/leads/{leadID}.
func (h *LeadHandler) Delete(w http.ResponseWriter, r *http.Request) {
	leadID := chi.URLParam(r, "leadID")

	if err := h.svc.Delete(r.Context(), leadID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", "lead not found")
			return
		}
		slog.Error("failed to delete lead", "error", err, "id", leadID)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to delete lead")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "lead deleted"})
}

// Count handles GET /api/v1/projects/{projectID}/leads/count.
func (h *LeadHandler) Count(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")

	count, err := h.svc.Count(r.Context(), projectID)
	if err != nil {
		slog.Error("failed to count leads", "error", err, "projectID", projectID)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to count leads")
		return
	}

	respondJSON(w, http.StatusOK, map[string]int{"count": count})
}

// Export handles GET /api/v1/projects/{projectID}/leads/export.
func (h *LeadHandler) Export(w http.ResponseWriter, r *http.Request) {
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

	leads, err := h.svc.Export(r.Context(), projectID, dateFrom, dateTo)
	if err != nil {
		slog.Error("failed to export leads", "error", err, "projectID", projectID)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to export leads")
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=leads_%s.csv", projectID))
	w.WriteHeader(http.StatusOK)

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Write header row.
	writer.Write([]string{
		"id", "name", "phone",
		"utm_source", "utm_medium", "utm_campaign", "utm_term", "utm_content",
		"custom_fields", "created_at",
	})

	// Write data rows.
	for _, l := range leads {
		writer.Write([]string{
			l.ID,
			l.Name,
			l.Phone,
			l.UTMSource,
			l.UTMMedium,
			l.UTMCampaign,
			l.UTMTerm,
			l.UTMContent,
			string(l.CustomFields),
			l.CreatedAt.Format(time.RFC3339),
		})
	}
}
