package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/service"
)

// DomainHandler provides HTTP handlers for domain management.
type DomainHandler struct {
	svc *service.DomainService
}

// NewDomainHandler creates a new DomainHandler.
func NewDomainHandler(svc *service.DomainService) *DomainHandler {
	return &DomainHandler{svc: svc}
}

// Routes registers domain routes under /api/v1/projects/{projectID}/domains.
func (h *DomainHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	r.Post("/", h.Add)
	r.Delete("/{id}", h.Remove)
	return r
}

// List handles GET /api/v1/projects/{projectID}/domains.
func (h *DomainHandler) List(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")

	domains, err := h.svc.List(r.Context(), projectID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "list_domains_failed", err.Error())
		return
	}

	if domains == nil {
		domains = []domain.Domain{} // ensure JSON array, not null
	}

	respondJSON(w, http.StatusOK, domains)
}

// addDomainRequest is the JSON body for POST /domains.
type addDomainRequest struct {
	Domain    string `json:"domain"`
	IsPrimary bool   `json:"is_primary"`
}

// Add handles POST /api/v1/projects/{projectID}/domains.
func (h *DomainHandler) Add(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")

	var req addDomainRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	if req.Domain == "" {
		respondError(w, http.StatusBadRequest, "validation_error", "domain is required")
		return
	}

	d, err := h.svc.Add(r.Context(), projectID, req.Domain, req.IsPrimary)
	if err != nil {
		respondError(w, http.StatusUnprocessableEntity, "add_domain_failed", err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, d)
}

// Remove handles DELETE /api/v1/projects/{projectID}/domains/{id}.
func (h *DomainHandler) Remove(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.svc.Remove(r.Context(), id); err != nil {
		respondError(w, http.StatusNotFound, "remove_domain_failed", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"deleted": id})
}
