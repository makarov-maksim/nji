package handlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"lp.ag-media.ru/internal/repository"
	"lp.ag-media.ru/internal/service"
)

// DeploymentHandler handles HTTP requests for deployment operations.
type DeploymentHandler struct {
	deploySvc  *service.DeployService
	deployRepo *repository.DeploymentRepository
}

// NewDeploymentHandler creates a new DeploymentHandler.
func NewDeploymentHandler(deploySvc *service.DeployService, deployRepo *repository.DeploymentRepository) *DeploymentHandler {
	return &DeploymentHandler{
		deploySvc:  deploySvc,
		deployRepo: deployRepo,
	}
}

// Routes registers deployment routes under /api/v1/projects/{projectID}.
func (h *DeploymentHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/deploy", h.Deploy)
	r.Post("/deploy/upload", h.DeployUpload)
	r.Get("/deployments", h.List)
	r.Get("/deployments/{id}", h.Get)
	r.Get("/deployments/{id}/logs", h.Logs)
	r.Post("/deployments/{id}/rollback", h.Rollback)
	return r
}

// deployRequest is the JSON body for POST /deploy.
type deployRequest struct {
	Source string `json:"source"`
	GitRef string `json:"git_ref,omitempty"`
	Image  string `json:"image,omitempty"`
}

// Deploy handles POST /api/v1/projects/{projectID}/deploy.
func (h *DeploymentHandler) Deploy(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")
	if projectID == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "project ID is required")
		return
	}

	var req deployRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	if req.Source == "" {
		respondError(w, http.StatusBadRequest, "validation_error", "source is required")
		return
	}

	opts := service.DeployOptions{
		GitRef:    req.GitRef,
		ImageName: req.Image,
	}

	dep, err := h.deploySvc.Deploy(r.Context(), projectID, req.Source, opts)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		if strings.Contains(err.Error(), "invalid deploy source") {
			respondError(w, http.StatusBadRequest, "validation_error", err.Error())
			return
		}
		slog.Error("deploy failed", "project_id", projectID, "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to start deployment")
		return
	}

	respondJSON(w, http.StatusAccepted, dep)
}

// DeployUpload handles POST /api/v1/projects/{projectID}/deploy/upload.
func (h *DeploymentHandler) DeployUpload(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")
	if projectID == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "project ID is required")
		return
	}

	// Parse multipart form with 500MB max.
	if err := r.ParseMultipartForm(500 << 20); err != nil {
		respondError(w, http.StatusBadRequest, "bad_request", "failed to parse multipart form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "bad_request", "file is required")
		return
	}
	defer file.Close()

	// Save uploaded file to temp directory.
	tmpDir, err := os.MkdirTemp("", "nji-upload-*")
	if err != nil {
		slog.Error("failed to create temp dir", "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to process upload")
		return
	}

	archivePath := filepath.Join(tmpDir, header.Filename)
	outFile, err := os.Create(archivePath)
	if err != nil {
		os.RemoveAll(tmpDir)
		slog.Error("failed to create temp file", "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to process upload")
		return
	}

	if _, err := io.Copy(outFile, file); err != nil {
		outFile.Close()
		os.RemoveAll(tmpDir)
		slog.Error("failed to save upload", "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to save upload")
		return
	}
	outFile.Close()

	source := r.FormValue("source")
	if source == "" {
		source = "archive"
	}

	opts := service.DeployOptions{
		ArchivePath: archivePath,
	}

	dep, err := h.deploySvc.Deploy(r.Context(), projectID, source, opts)
	if err != nil {
		os.RemoveAll(tmpDir)
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		slog.Error("deploy upload failed", "project_id", projectID, "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to start deployment")
		return
	}

	respondJSON(w, http.StatusAccepted, dep)
}

// List handles GET /api/v1/projects/{projectID}/deployments.
func (h *DeploymentHandler) List(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")
	if projectID == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "project ID is required")
		return
	}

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

	offset := (page - 1) * perPage
	deployments, total, err := h.deployRepo.ListByProject(r.Context(), projectID, perPage, offset)
	if err != nil {
		slog.Error("failed to list deployments", "project_id", projectID, "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to list deployments")
		return
	}

	respondList(w, deployments, total, page, perPage)
}

// Get handles GET /api/v1/projects/{projectID}/deployments/{id}.
func (h *DeploymentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	dep, err := h.deployRepo.GetByID(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", "deployment not found")
			return
		}
		slog.Error("failed to get deployment", "id", id, "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to get deployment")
		return
	}

	respondJSON(w, http.StatusOK, dep)
}

// Logs handles GET /api/v1/projects/{projectID}/deployments/{id}/logs.
func (h *DeploymentHandler) Logs(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	dep, err := h.deployRepo.GetByID(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", "deployment not found")
			return
		}
		slog.Error("failed to get deployment for logs", "id", id, "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to get deployment")
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(dep.BuildLog))
}

// Rollback handles POST /api/v1/projects/{projectID}/deployments/{id}/rollback.
func (h *DeploymentHandler) Rollback(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")
	id := chi.URLParam(r, "id")

	dep, err := h.deploySvc.Rollback(r.Context(), projectID, id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		if strings.Contains(err.Error(), "does not belong") || strings.Contains(err.Error(), "no docker image") {
			respondError(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		slog.Error("rollback failed", "project_id", projectID, "deployment_id", id, "error", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to rollback")
		return
	}

	respondJSON(w, http.StatusAccepted, dep)
}
