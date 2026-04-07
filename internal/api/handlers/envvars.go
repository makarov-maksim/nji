package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/service"
)

// EnvVarHandler обрабатывает HTTP-запросы для переменных окружения.
type EnvVarHandler struct {
	svc *service.EnvVarService
}

func NewEnvVarHandler(svc *service.EnvVarService) *EnvVarHandler {
	return &EnvVarHandler{svc: svc}
}

// Routes регистрирует маршруты для переменных окружения.
func (h *EnvVarHandler) Routes(r chi.Router) {
	r.Get("/env", h.List)
	r.Put("/env", h.BulkSet)
	r.Delete("/env/{key}", h.Delete)
}

// bulkSetRequest описывает тело PUT-запроса для массовой установки переменных.
type bulkSetRequest struct {
	Vars []domain.EnvVarEntry `json:"vars"`
}

// List возвращает список переменных окружения проекта (без значений).
func (h *EnvVarHandler) List(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")
	if projectID == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "project ID is required")
		return
	}

	entries, err := h.svc.List(r.Context(), projectID)
	if err != nil {
		slog.Error("envvar list failed", "project_id", projectID, "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to list environment variables")
		return
	}

	respondJSON(w, http.StatusOK, entries)
}

// BulkSet массово устанавливает переменные окружения проекта.
func (h *EnvVarHandler) BulkSet(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")
	if projectID == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "project ID is required")
		return
	}

	var req bulkSetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	if len(req.Vars) == 0 {
		respondError(w, http.StatusBadRequest, "bad_request", "vars must not be empty")
		return
	}

	for _, v := range req.Vars {
		if v.Key == "" {
			respondError(w, http.StatusBadRequest, "bad_request", "each var must have a non-empty key")
			return
		}
	}

	if err := h.svc.BulkSet(r.Context(), projectID, req.Vars); err != nil {
		slog.Error("envvar bulk set failed", "project_id", projectID, "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to set environment variables")
		return
	}

	respondJSON(w, http.StatusOK, map[string]int{"updated": len(req.Vars)})
}

// Delete удаляет одну переменную окружения проекта.
func (h *EnvVarHandler) Delete(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")
	if projectID == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "project ID is required")
		return
	}

	key := chi.URLParam(r, "key")
	if key == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "key is required")
		return
	}

	if err := h.svc.Delete(r.Context(), projectID, key); err != nil {
		slog.Error("envvar delete failed", "project_id", projectID, "key", key, "error", err)
		respondError(w, http.StatusNotFound, "not_found", "environment variable not found")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"deleted": key})
}
