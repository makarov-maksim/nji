package service

import (
	"context"
	"fmt"
	"regexp"

	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/repository"
)

var domainNameRe = regexp.MustCompile(
	`^[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)*$`,
)

const maxDomainLength = 255

// DomainService implements domain management business logic.
type DomainService struct {
	repo *repository.DomainRepository
}

// NewDomainService creates a new DomainService.
func NewDomainService(repo *repository.DomainRepository) *DomainService {
	return &DomainService{repo: repo}
}

// Add validates the domain name, checks uniqueness, and creates a new domain record.
func (s *DomainService) Add(ctx context.Context, projectID, domainName string, isPrimary bool) (*domain.Domain, error) {
	if len(domainName) == 0 || len(domainName) > maxDomainLength {
		return nil, fmt.Errorf("domain name must be between 1 and %d characters", maxDomainLength)
	}
	if !domainNameRe.MatchString(domainName) {
		return nil, fmt.Errorf("invalid domain name format: %s", domainName)
	}

	// Check uniqueness across all projects.
	existing, err := s.repo.GetByDomainName(ctx, domainName)
	if err != nil {
		return nil, fmt.Errorf("checking domain uniqueness: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("domain already exists: %s", domainName)
	}

	d := &domain.Domain{
		ProjectID: projectID,
		Domain:    domainName,
		IsPrimary: isPrimary,
		SSLStatus: domain.SSLStatusPending,
	}
	if err := s.repo.Create(ctx, d); err != nil {
		return nil, fmt.Errorf("creating domain: %w", err)
	}

	return d, nil
}

// List returns all domains for a given project.
func (s *DomainService) List(ctx context.Context, projectID string) ([]domain.Domain, error) {
	domains, err := s.repo.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing domains: %w", err)
	}
	return domains, nil
}

// Remove deletes a domain by ID.
func (s *DomainService) Remove(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("removing domain: %w", err)
	}
	return nil
}
