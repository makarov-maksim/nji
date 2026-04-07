package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lp.ag-media.ru/internal/domain"
)

// LeadFilter holds optional filters for listing leads.
type LeadFilter struct {
	DateFrom *time.Time
	DateTo   *time.Time
}

// LeadRepository provides CRUD operations for leads in PostgreSQL.
type LeadRepository struct {
	pool *pgxpool.Pool
}

// NewLeadRepository creates a new LeadRepository.
func NewLeadRepository(pool *pgxpool.Pool) *LeadRepository {
	return &LeadRepository{pool: pool}
}

// scanLead scans a row into a Lead, handling nullable fields.
func scanLead(scan func(dest ...any) error) (*domain.Lead, error) {
	l := &domain.Lead{}
	var customFields *[]byte
	err := scan(
		&l.ID, &l.ProjectID, &l.FormName, &l.Name, &l.Phone,
		&customFields,
		&l.UTMSource, &l.UTMMedium, &l.UTMCampaign, &l.UTMTerm, &l.UTMContent,
		&l.IPAddress, &l.UserAgent, &l.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if customFields != nil {
		l.CustomFields = *customFields
	}
	return l, nil
}

const leadColumns = `id, project_id, form_name, name, phone, custom_fields,
	utm_source, utm_medium, utm_campaign, utm_term, utm_content,
	ip_address, user_agent, created_at`

// Create inserts a new lead and sets its ID and created_at from RETURNING.
func (r *LeadRepository) Create(ctx context.Context, lead *domain.Lead) error {
	query := `
		INSERT INTO leads (
			project_id, form_name, name, phone, custom_fields,
			utm_source, utm_medium, utm_campaign, utm_term, utm_content,
			ip_address, user_agent
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12
		)
		RETURNING id, created_at`

	return r.pool.QueryRow(ctx, query,
		lead.ProjectID,
		lead.FormName,
		lead.Name,
		lead.Phone,
		lead.CustomFields,
		lead.UTMSource,
		lead.UTMMedium,
		lead.UTMCampaign,
		lead.UTMTerm,
		lead.UTMContent,
		lead.IPAddress,
		lead.UserAgent,
	).Scan(&lead.ID, &lead.CreatedAt)
}

// GetByID retrieves a lead by its ID.
func (r *LeadRepository) GetByID(ctx context.Context, id string) (*domain.Lead, error) {
	query := `SELECT ` + leadColumns + ` FROM leads WHERE id = $1`

	l, err := scanLead(r.pool.QueryRow(ctx, query, id).Scan)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("lead not found: %s", id)
		}
		return nil, fmt.Errorf("querying lead by id: %w", err)
	}
	return l, nil
}

// ListByProject returns a paginated list of leads for a project with optional date filters.
func (r *LeadRepository) ListByProject(ctx context.Context, projectID string, filter LeadFilter, limit, offset int) ([]domain.Lead, int, error) {
	// Build WHERE clause dynamically.
	where := "WHERE project_id = $1"
	args := []any{projectID}
	argIdx := 2

	if filter.DateFrom != nil {
		where += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, *filter.DateFrom)
		argIdx++
	}
	if filter.DateTo != nil {
		where += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, *filter.DateTo)
		argIdx++
	}

	// Count total matching rows.
	var total int
	countQuery := "SELECT COUNT(*) FROM leads " + where
	err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting leads: %w", err)
	}

	if total == 0 {
		return []domain.Lead{}, 0, nil
	}

	// Fetch page.
	query := fmt.Sprintf("SELECT %s FROM leads %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d",
		leadColumns, where, argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("listing leads: %w", err)
	}
	defer rows.Close()

	var leads []domain.Lead
	for rows.Next() {
		l, err := scanLead(rows.Scan)
		if err != nil {
			return nil, 0, fmt.Errorf("scanning lead row: %w", err)
		}
		leads = append(leads, *l)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterating lead rows: %w", err)
	}

	return leads, total, nil
}

// Delete removes a lead by its ID.
func (r *LeadRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, "DELETE FROM leads WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("deleting lead: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("lead not found: %s", id)
	}
	return nil
}

// CountByProject returns the total number of leads for a project.
func (r *LeadRepository) CountByProject(ctx context.Context, projectID string) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM leads WHERE project_id = $1",
		projectID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting leads by project: %w", err)
	}
	return count, nil
}

// ListAllByProject returns all leads for a project with optional date filters (no pagination, for CSV export).
func (r *LeadRepository) ListAllByProject(ctx context.Context, projectID string, filter LeadFilter) ([]domain.Lead, error) {
	where := "WHERE project_id = $1"
	args := []any{projectID}
	argIdx := 2

	if filter.DateFrom != nil {
		where += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, *filter.DateFrom)
		argIdx++
	}
	if filter.DateTo != nil {
		where += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, *filter.DateTo)
		argIdx++
	}

	query := fmt.Sprintf("SELECT %s FROM leads %s ORDER BY created_at DESC", leadColumns, where)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing all leads: %w", err)
	}
	defer rows.Close()

	var leads []domain.Lead
	for rows.Next() {
		l, err := scanLead(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("scanning lead row: %w", err)
		}
		leads = append(leads, *l)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating lead rows: %w", err)
	}

	return leads, nil
}
