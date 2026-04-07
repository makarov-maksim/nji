package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"lp.ag-media.ru/internal/service"
)

// ProjectHandler handles HTTP requests for project management.
type ProjectHandler struct {
	svc *service.ProjectService
}

// NewProjectHandler creates a new ProjectHandler.
func NewProjectHandler(svc *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

// Routes registers project routes on the given router.
func (h *ProjectHandler) Routes(r chi.Router) {
	r.Get("/api/v1/projects", h.List)
	r.Post("/api/v1/projects", h.Create)
	r.Get("/api/v1/projects/{projectID}", h.Get)
	r.Patch("/api/v1/projects/{projectID}", h.Update)
	r.Delete("/api/v1/projects/{projectID}", h.Delete)
}

var validNameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]*[a-zA-Z0-9]$|^[a-zA-Z0-9]$`)

// validateCreateRequest validates a CreateProjectRequest and returns an error message if invalid.
func validateCreateRequest(req *service.CreateProjectRequest) string {
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 100 {
		return "name must be between 2 and 100 characters"
	}
	if !validNameRe.MatchString(name) {
		return "name must contain only alphanumeric characters and hyphens, and cannot start or end with a hyphen"
	}

	if req.Port != 0 && (req.Port < 1 || req.Port > 65535) {
		return "port must be between 1 and 65535"
	}
	if req.CPULimit != 0 && req.CPULimit <= 0 {
		return "cpu_limit must be greater than 0"
	}
	if req.MemoryLimit != 0 && req.MemoryLimit <= 0 {
		return "memory_limit must be greater than 0"
	}

	return ""
}

// List handles GET /api/v1/projects.
func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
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

	projects, total, err := h.svc.List(r.Context(), page, perPage)
	if err != nil {
		slog.Error("failed to list projects", "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to list projects")
		return
	}

	respondList(w, projects, total, page, perPage)
}

// Create handles POST /api/v1/projects.
func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req service.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}

	if msg := validateCreateRequest(&req); msg != "" {
		respondError(w, http.StatusBadRequest, "validation_error", msg)
		return
	}

	project, err := h.svc.Create(r.Context(), req)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			respondError(w, http.StatusConflict, "conflict", err.Error())
			return
		}
		slog.Error("failed to create project", "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to create project")
		return
	}

	respondJSON(w, http.StatusCreated, project)
}

// Get handles GET /api/v1/projects/{id}.
func (h *ProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "projectID")

	project, err := h.svc.Get(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", "project not found")
			return
		}
		slog.Error("failed to get project", "error", err, "id", id)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to get project")
		return
	}

	respondJSON(w, http.StatusOK, project)
}

// Update handles PATCH /api/v1/projects/{id}.
func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "projectID")

	var req service.UpdateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "invalid JSON body")
		return
	}

	// Validate optional fields if provided.
	if req.Port != nil && (*req.Port < 1 || *req.Port > 65535) {
		respondError(w, http.StatusBadRequest, "validation_error", "port must be between 1 and 65535")
		return
	}
	if req.CPULimit != nil && *req.CPULimit <= 0 {
		respondError(w, http.StatusBadRequest, "validation_error", "cpu_limit must be greater than 0")
		return
	}
	if req.MemoryLimit != nil && *req.MemoryLimit <= 0 {
		respondError(w, http.StatusBadRequest, "validation_error", "memory_limit must be greater than 0")
		return
	}

	project, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", "project not found")
			return
		}
		slog.Error("failed to update project", "error", err, "id", id)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to update project")
		return
	}

	respondJSON(w, http.StatusOK, project)
}

// Delete handles DELETE /api/v1/projects/{id}.
func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "projectID")

	if err := h.svc.Delete(r.Context(), id); err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", "project not found")
			return
		}
		slog.Error("failed to delete project", "error", err, "id", id)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to delete project")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "project deleted"})
}
