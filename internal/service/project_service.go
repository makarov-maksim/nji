package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"

	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/repository"
)

// CreateProjectRequest holds fields for creating a new project.
type CreateProjectRequest struct {
	Name           string  `json:"name"`
	DisplayName    string  `json:"display_name"`
	Description    string  `json:"description"`
	GitURL         string  `json:"git_url"`
	GitBranch      string  `json:"git_branch"`
	BuildCommand   string  `json:"build_command"`
	InstallCommand string  `json:"install_command"`
	NodeVersion    string  `json:"node_version"`
	Port           int     `json:"port"`
	CPULimit       float64 `json:"cpu_limit"`
	MemoryLimit    int64   `json:"memory_limit"`
	AutoDeploy     bool    `json:"auto_deploy"`
}

// UpdateProjectRequest holds optional fields for partially updating a project.
type UpdateProjectRequest struct {
	DisplayName    *string  `json:"display_name"`
	Description    *string  `json:"description"`
	GitURL         *string  `json:"git_url"`
	GitBranch      *string  `json:"git_branch"`
	BuildCommand   *string  `json:"build_command"`
	InstallCommand *string  `json:"install_command"`
	NodeVersion    *string  `json:"node_version"`
	Port           *int     `json:"port"`
	CPULimit       *float64 `json:"cpu_limit"`
	MemoryLimit    *int64   `json:"memory_limit"`
	AutoDeploy     *bool    `json:"auto_deploy"`
}

// ProjectService provides business logic for project management.
type ProjectService struct {
	repo            *repository.ProjectRepository
	domainRepo      *repository.DomainRepository
	technicalDomain string // e.g. "lp.ag-media.ru"
}

// NewProjectService creates a new ProjectService.
func NewProjectService(repo *repository.ProjectRepository, domainRepo *repository.DomainRepository, technicalDomain string) *ProjectService {
	return &ProjectService{repo: repo, domainRepo: domainRepo, technicalDomain: technicalDomain}
}

var nonAlphanumericRe = regexp.MustCompile(`[^a-z0-9]+`)

// generateSlug creates a URL-safe slug from a name.
// Lowercase, replace non-alphanumeric with hyphens, trim hyphens, max 100 chars.
func generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = nonAlphanumericRe.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	if len(slug) > 100 {
		slug = slug[:100]
		slug = strings.TrimRight(slug, "-")
	}
	return slug
}

// generateWebhookSecret generates 32 random bytes encoded as hex.
func generateWebhookSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating webhook secret: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// Create creates a new project with a generated slug and webhook secret.
func (s *ProjectService) Create(ctx context.Context, req CreateProjectRequest) (*domain.Project, error) {
	slug := generateSlug(req.Name)

	// Check name uniqueness.
	_, err := s.repo.GetByName(ctx, slug)
	if err == nil {
		return nil, fmt.Errorf("project with name %q already exists", slug)
	}

	secret, err := generateWebhookSecret()
	if err != nil {
		return nil, err
	}

	// Apply defaults.
	gitBranch := req.GitBranch
	if gitBranch == "" {
		gitBranch = "main"
	}
	buildCommand := req.BuildCommand
	if buildCommand == "" {
		buildCommand = "npm run build"
	}
	installCommand := req.InstallCommand
	if installCommand == "" {
		installCommand = "npm install"
	}
	nodeVersion := req.NodeVersion
	if nodeVersion == "" {
		nodeVersion = "20"
	}
	port := req.Port
	if port == 0 {
		port = 3000
	}
	cpuLimit := req.CPULimit
	if cpuLimit == 0 {
		cpuLimit = 1.0
	}
	memoryLimit := req.MemoryLimit
	if memoryLimit == 0 {
		memoryLimit = 536870912 // 512 MB in bytes
	}

	displayName := req.DisplayName
	if displayName == "" {
		displayName = req.Name
	}

	project := &domain.Project{
		Name:           slug,
		DisplayName:    displayName,
		Description:    req.Description,
		GitURL:         req.GitURL,
		GitBranch:      gitBranch,
		BuildCommand:   buildCommand,
		InstallCommand: installCommand,
		NodeVersion:    nodeVersion,
		Port:           port,
		CPULimit:       cpuLimit,
		MemoryLimit:    memoryLimit,
		AutoDeploy:     req.AutoDeploy,
		WebhookSecret:  secret,
		Status:         domain.ProjectStatusCreated,
	}

	if err := s.repo.Create(ctx, project); err != nil {
		return nil, fmt.Errorf("creating project: %w", err)
	}

	// Auto-create technical domain (<slug>.<technicalDomain>)
	if s.technicalDomain != "" && s.domainRepo != nil {
		techDomain := &domain.Domain{
			ProjectID: project.ID,
			Domain:    slug + "." + s.technicalDomain,
			IsPrimary: true,
			SSLStatus: domain.SSLStatusPending,
		}
		if err := s.domainRepo.Create(ctx, techDomain); err != nil {
			// Log but don't fail project creation
			fmt.Printf("warning: failed to create technical domain: %v\n", err)
		}
	}

	return project, nil
}

// Get retrieves a project by ID.
func (s *ProjectService) Get(ctx context.Context, id string) (*domain.Project, error) {
	return s.repo.GetByID(ctx, id)
}

// List returns a paginated list of projects.
func (s *ProjectService) List(ctx context.Context, page, perPage int) ([]domain.Project, int, error) {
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
	return s.repo.List(ctx, perPage, offset)
}

// Update performs a partial update on a project.
func (s *ProjectService) Update(ctx context.Context, id string, req UpdateProjectRequest) (*domain.Project, error) {
	project, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.DisplayName != nil {
		project.DisplayName = *req.DisplayName
	}
	if req.Description != nil {
		project.Description = *req.Description
	}
	if req.GitURL != nil {
		project.GitURL = *req.GitURL
	}
	if req.GitBranch != nil {
		project.GitBranch = *req.GitBranch
	}
	if req.BuildCommand != nil {
		project.BuildCommand = *req.BuildCommand
	}
	if req.InstallCommand != nil {
		project.InstallCommand = *req.InstallCommand
	}
	if req.NodeVersion != nil {
		project.NodeVersion = *req.NodeVersion
	}
	if req.Port != nil {
		project.Port = *req.Port
	}
	if req.CPULimit != nil {
		project.CPULimit = *req.CPULimit
	}
	if req.MemoryLimit != nil {
		project.MemoryLimit = *req.MemoryLimit
	}
	if req.AutoDeploy != nil {
		project.AutoDeploy = *req.AutoDeploy
	}

	if err := s.repo.Update(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

// Delete removes a project by ID.
func (s *ProjectService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
