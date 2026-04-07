package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/repository"
)

// SubmitLeadRequest holds the fields for submitting a new lead.
type SubmitLeadRequest struct {
	Project      string          `json:"project"`
	FormName     string          `json:"form_name"`
	Name         string          `json:"name"`
	Phone        string          `json:"phone"`
	CustomFields json.RawMessage `json:"custom_fields,omitempty"`
	UTMSource    string          `json:"utm_source"`
	UTMMedium    string          `json:"utm_medium"`
	UTMCampaign  string          `json:"utm_campaign"`
	UTMTerm      string          `json:"utm_term"`
	UTMContent   string          `json:"utm_content"`
}

// LeadService provides business logic for lead management.
type LeadService struct {
	leadRepo    *repository.LeadRepository
	projectRepo *repository.ProjectRepository
}

// NewLeadService creates a new LeadService.
func NewLeadService(leadRepo *repository.LeadRepository, projectRepo *repository.ProjectRepository) *LeadService {
	return &LeadService{leadRepo: leadRepo, projectRepo: projectRepo}
}

// Submit validates and creates a new lead.
func (s *LeadService) Submit(ctx context.Context, req SubmitLeadRequest, ip, userAgent string) (*domain.Lead, error) {
	// Validate name.
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if len(name) > 255 {
		return nil, fmt.Errorf("name must be at most 255 characters")
	}

	// Validate phone.
	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		return nil, fmt.Errorf("phone is required")
	}
	if len(phone) > 50 {
		return nil, fmt.Errorf("phone must be at most 50 characters")
	}

	// Resolve project: try by name first, then by ID.
	project, err := s.projectRepo.GetByName(ctx, req.Project)
	if err != nil {
		project, err = s.projectRepo.GetByID(ctx, req.Project)
		if err != nil {
			return nil, fmt.Errorf("project not found: %s", req.Project)
		}
	}

	// Validate custom_fields is valid JSON if provided.
	if len(req.CustomFields) > 0 {
		var js json.RawMessage
		if err := json.Unmarshal(req.CustomFields, &js); err != nil {
			return nil, fmt.Errorf("custom_fields must be valid JSON")
		}
	}

	customFields := req.CustomFields
	if len(customFields) == 0 {
		customFields = json.RawMessage(`{}`)
	}

	lead := &domain.Lead{
		ProjectID:    project.ID,
		FormName:     req.FormName,
		Name:         name,
		Phone:        phone,
		CustomFields: customFields,
		UTMSource:    req.UTMSource,
		UTMMedium:    req.UTMMedium,
		UTMCampaign:  req.UTMCampaign,
		UTMTerm:      req.UTMTerm,
		UTMContent:   req.UTMContent,
		IPAddress:    ip,
		UserAgent:    userAgent,
	}

	if err := s.leadRepo.Create(ctx, lead); err != nil {
		return nil, fmt.Errorf("creating lead: %w", err)
	}

	return lead, nil
}

// List returns a paginated list of leads for a project with optional date filters.
func (s *LeadService) List(ctx context.Context, projectID string, dateFrom, dateTo *time.Time, page, perPage int) ([]domain.Lead, int, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	offset := (page - 1) * perPage

	filter := repository.LeadFilter{
		DateFrom: dateFrom,
		DateTo:   dateTo,
	}

	return s.leadRepo.ListByProject(ctx, projectID, filter, perPage, offset)
}

// Get retrieves a lead by ID.
func (s *LeadService) Get(ctx context.Context, id string) (*domain.Lead, error) {
	return s.leadRepo.GetByID(ctx, id)
}

// Delete removes a lead by ID.
func (s *LeadService) Delete(ctx context.Context, id string) error {
	return s.leadRepo.Delete(ctx, id)
}

// Count returns the total number of leads for a project.
func (s *LeadService) Count(ctx context.Context, projectID string) (int, error) {
	return s.leadRepo.CountByProject(ctx, projectID)
}

// Export returns all leads for a project with optional date filters (for CSV export).
func (s *LeadService) Export(ctx context.Context, projectID string, dateFrom, dateTo *time.Time) ([]domain.Lead, error) {
	filter := repository.LeadFilter{
		DateFrom: dateFrom,
		DateTo:   dateTo,
	}
	return s.leadRepo.ListAllByProject(ctx, projectID, filter)
}
