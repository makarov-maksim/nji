package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lp.ag-media.ru/internal/domain"
)

// ProjectRepository provides CRUD operations for projects in PostgreSQL.
type ProjectRepository struct {
	pool *pgxpool.Pool
}

// NewProjectRepository creates a new ProjectRepository.
func NewProjectRepository(pool *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{pool: pool}
}

// Create inserts a new project and sets its ID from gen_random_uuid().
func (r *ProjectRepository) Create(ctx context.Context, project *domain.Project) error {
	query := `
		INSERT INTO projects (
			id, name, display_name, description, git_url, git_branch,
			build_command, install_command, node_version, port,
			cpu_limit, memory_limit, auto_deploy, webhook_secret,
			status, created_at, updated_at
		) VALUES (
			gen_random_uuid(), $1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, $13,
			$14, NOW(), NOW()
		)
		RETURNING id, created_at, updated_at`

	return r.pool.QueryRow(ctx, query,
		project.Name,
		project.DisplayName,
		project.Description,
		project.GitURL,
		project.GitBranch,
		project.BuildCommand,
		project.InstallCommand,
		project.NodeVersion,
		project.Port,
		project.CPULimit,
		project.MemoryLimit,
		project.AutoDeploy,
		project.WebhookSecret,
		project.Status,
	).Scan(&project.ID, &project.CreatedAt, &project.UpdatedAt)
}

// GetByID retrieves a project by its ID.
func (r *ProjectRepository) GetByID(ctx context.Context, id string) (*domain.Project, error) {
	query := `
		SELECT id, name, display_name, description, git_url, git_branch,
			build_command, install_command, node_version, port,
			cpu_limit, memory_limit, auto_deploy, webhook_secret,
			status, created_at, updated_at
		FROM projects
		WHERE id = $1`

	p := &domain.Project{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.Name, &p.DisplayName, &p.Description,
		&p.GitURL, &p.GitBranch, &p.BuildCommand, &p.InstallCommand,
		&p.NodeVersion, &p.Port, &p.CPULimit, &p.MemoryLimit,
		&p.AutoDeploy, &p.WebhookSecret, &p.Status,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("project not found: %s", id)
		}
		return nil, fmt.Errorf("querying project by id: %w", err)
	}
	return p, nil
}

// GetByName retrieves a project by its name (slug).
func (r *ProjectRepository) GetByName(ctx context.Context, name string) (*domain.Project, error) {
	query := `
		SELECT id, name, display_name, description, git_url, git_branch,
			build_command, install_command, node_version, port,
			cpu_limit, memory_limit, auto_deploy, webhook_secret,
			status, created_at, updated_at
		FROM projects
		WHERE name = $1`

	p := &domain.Project{}
	err := r.pool.QueryRow(ctx, query, name).Scan(
		&p.ID, &p.Name, &p.DisplayName, &p.Description,
		&p.GitURL, &p.GitBranch, &p.BuildCommand, &p.InstallCommand,
		&p.NodeVersion, &p.Port, &p.CPULimit, &p.MemoryLimit,
		&p.AutoDeploy, &p.WebhookSecret, &p.Status,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("project not found: %s", name)
		}
		return nil, fmt.Errorf("querying project by name: %w", err)
	}
	return p, nil
}

// List returns a paginated list of projects and the total count.
func (r *ProjectRepository) List(ctx context.Context, limit, offset int) ([]domain.Project, int, error) {
	var total int
	err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM projects").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting projects: %w", err)
	}

	if total == 0 {
		return []domain.Project{}, 0, nil
	}

	query := `
		SELECT id, name, display_name, description, git_url, git_branch,
			build_command, install_command, node_version, port,
			cpu_limit, memory_limit, auto_deploy, webhook_secret,
			status, created_at, updated_at
		FROM projects
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("listing projects: %w", err)
	}
	defer rows.Close()

	var projects []domain.Project
	for rows.Next() {
		var p domain.Project
		if err := rows.Scan(
			&p.ID, &p.Name, &p.DisplayName, &p.Description,
			&p.GitURL, &p.GitBranch, &p.BuildCommand, &p.InstallCommand,
			&p.NodeVersion, &p.Port, &p.CPULimit, &p.MemoryLimit,
			&p.AutoDeploy, &p.WebhookSecret, &p.Status,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scanning project row: %w", err)
		}
		projects = append(projects, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterating project rows: %w", err)
	}

	return projects, total, nil
}

// Update updates a project by its ID and sets updated_at to NOW().
func (r *ProjectRepository) Update(ctx context.Context, project *domain.Project) error {
	query := `
		UPDATE projects SET
			name = $2,
			display_name = $3,
			description = $4,
			git_url = $5,
			git_branch = $6,
			build_command = $7,
			install_command = $8,
			node_version = $9,
			port = $10,
			cpu_limit = $11,
			memory_limit = $12,
			auto_deploy = $13,
			webhook_secret = $14,
			status = $15,
			updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at`

	err := r.pool.QueryRow(ctx, query,
		project.ID,
		project.Name,
		project.DisplayName,
		project.Description,
		project.GitURL,
		project.GitBranch,
		project.BuildCommand,
		project.InstallCommand,
		project.NodeVersion,
		project.Port,
		project.CPULimit,
		project.MemoryLimit,
		project.AutoDeploy,
		project.WebhookSecret,
		project.Status,
	).Scan(&project.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("project not found: %s", project.ID)
		}
		return fmt.Errorf("updating project: %w", err)
	}
	return nil
}

// Delete removes a project by its ID.
func (r *ProjectRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, "DELETE FROM projects WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("deleting project: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("project not found: %s", id)
	}
	return nil
}

// GetByGitURL retrieves a project by its git URL.
func (r *ProjectRepository) GetByGitURL(ctx context.Context, gitURL string) (*domain.Project, error) {
	query := `
		SELECT id, name, display_name, description, git_url, git_branch,
			build_command, install_command, node_version, port,
			cpu_limit, memory_limit, auto_deploy, webhook_secret,
			status, created_at, updated_at
		FROM projects
		WHERE git_url = $1`

	p := &domain.Project{}
	err := r.pool.QueryRow(ctx, query, gitURL).Scan(
		&p.ID, &p.Name, &p.DisplayName, &p.Description,
		&p.GitURL, &p.GitBranch, &p.BuildCommand, &p.InstallCommand,
		&p.NodeVersion, &p.Port, &p.CPULimit, &p.MemoryLimit,
		&p.AutoDeploy, &p.WebhookSecret, &p.Status,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("project not found for git URL: %s", gitURL)
		}
		return nil, fmt.Errorf("querying project by git URL: %w", err)
	}
	return p, nil
}

// UpdateStatus updates only the status field of a project.
func (r *ProjectRepository) UpdateStatus(ctx context.Context, id, status string) error {
	result, err := r.pool.Exec(ctx,
		"UPDATE projects SET status = $2, updated_at = NOW() WHERE id = $1",
		id, status,
	)
	if err != nil {
		return fmt.Errorf("updating project status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("project not found: %s", id)
	}
	return nil
}
