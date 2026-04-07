package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lp.ag-media.ru/internal/domain"
)

// DeploymentRepository provides CRUD operations for deployments in PostgreSQL.
type DeploymentRepository struct {
	pool *pgxpool.Pool
}

// NewDeploymentRepository creates a new DeploymentRepository.
func NewDeploymentRepository(pool *pgxpool.Pool) *DeploymentRepository {
	return &DeploymentRepository{pool: pool}
}

// Create inserts a new deployment and sets its ID via RETURNING.
func (r *DeploymentRepository) Create(ctx context.Context, d *domain.Deployment) error {
	query := `
		INSERT INTO deployments (
			id, project_id, source, git_commit, git_message,
			docker_image, container_id, status, build_log, error_message,
			deployed_by, started_at, finished_at, created_at
		) VALUES (
			gen_random_uuid(), $1, $2, $3, $4,
			$5, $6, $7, $8, $9,
			$10, NOW(), NULL, NOW()
		)
		RETURNING id, started_at, created_at`

	// deployed_by must be nil (not empty string) for NULL UUID in PostgreSQL
	var deployedBy interface{}
	if d.DeployedBy != "" {
		deployedBy = d.DeployedBy
	}

	return r.pool.QueryRow(ctx, query,
		d.ProjectID,
		d.Source,
		d.GitCommit,
		d.GitMessage,
		d.DockerImage,
		d.ContainerID,
		d.Status,
		d.BuildLog,
		d.ErrorMessage,
		deployedBy,
	).Scan(&d.ID, &d.StartedAt, &d.CreatedAt)
}

// scanDeployment scans a row into a Deployment, handling nullable deployed_by.
func scanDeployment(scan func(dest ...any) error) (*domain.Deployment, error) {
	d := &domain.Deployment{}
	var deployedBy *string
	err := scan(
		&d.ID, &d.ProjectID, &d.Source, &d.GitCommit, &d.GitMessage,
		&d.DockerImage, &d.ContainerID, &d.Status, &d.BuildLog, &d.ErrorMessage,
		&deployedBy, &d.StartedAt, &d.FinishedAt, &d.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if deployedBy != nil {
		d.DeployedBy = *deployedBy
	}
	return d, nil
}

// GetByID retrieves a deployment by its ID.
func (r *DeploymentRepository) GetByID(ctx context.Context, id string) (*domain.Deployment, error) {
	query := `
		SELECT id, project_id, source, git_commit, git_message,
			docker_image, container_id, status, build_log, error_message,
			deployed_by, started_at, finished_at, created_at
		FROM deployments
		WHERE id = $1`

	d, err := scanDeployment(r.pool.QueryRow(ctx, query, id).Scan)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("deployment not found: %s", id)
		}
		return nil, fmt.Errorf("querying deployment by id: %w", err)
	}
	return d, nil
}

// ListByProject returns a paginated list of deployments for a project and the total count.
func (r *DeploymentRepository) ListByProject(ctx context.Context, projectID string, limit, offset int) ([]domain.Deployment, int, error) {
	var total int
	err := r.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM deployments WHERE project_id = $1",
		projectID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("counting deployments: %w", err)
	}

	if total == 0 {
		return []domain.Deployment{}, 0, nil
	}

	query := `
		SELECT id, project_id, source, git_commit, git_message,
			docker_image, container_id, status, build_log, error_message,
			deployed_by, started_at, finished_at, created_at
		FROM deployments
		WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, projectID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("listing deployments: %w", err)
	}
	defer rows.Close()

	var deployments []domain.Deployment
	for rows.Next() {
		d, err := scanDeployment(rows.Scan)
		if err != nil {
			return nil, 0, fmt.Errorf("scanning deployment row: %w", err)
		}
		deployments = append(deployments, *d)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterating deployment rows: %w", err)
	}

	return deployments, total, nil
}

// UpdateStatus updates the status of a deployment.
func (r *DeploymentRepository) UpdateStatus(ctx context.Context, id, status string) error {
	result, err := r.pool.Exec(ctx,
		"UPDATE deployments SET status = $2 WHERE id = $1",
		id, status,
	)
	if err != nil {
		return fmt.Errorf("updating deployment status: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("deployment not found: %s", id)
	}
	return nil
}

// SetContainerID sets the container_id field of a deployment.
func (r *DeploymentRepository) SetContainerID(ctx context.Context, id, containerID string) error {
	result, err := r.pool.Exec(ctx,
		"UPDATE deployments SET container_id = $2 WHERE id = $1",
		id, containerID,
	)
	if err != nil {
		return fmt.Errorf("setting deployment container_id: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("deployment not found: %s", id)
	}
	return nil
}

// SetDockerImage sets the docker_image field of a deployment.
func (r *DeploymentRepository) SetDockerImage(ctx context.Context, id, image string) error {
	result, err := r.pool.Exec(ctx,
		"UPDATE deployments SET docker_image = $2 WHERE id = $1",
		id, image,
	)
	if err != nil {
		return fmt.Errorf("setting deployment docker_image: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("deployment not found: %s", id)
	}
	return nil
}

// SetBuildLog sets the build_log field of a deployment.
func (r *DeploymentRepository) SetBuildLog(ctx context.Context, id, log string) error {
	result, err := r.pool.Exec(ctx,
		"UPDATE deployments SET build_log = $2 WHERE id = $1",
		id, log,
	)
	if err != nil {
		return fmt.Errorf("setting deployment build_log: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("deployment not found: %s", id)
	}
	return nil
}

// SetError sets the error_message field of a deployment.
func (r *DeploymentRepository) SetError(ctx context.Context, id, errMsg string) error {
	result, err := r.pool.Exec(ctx,
		"UPDATE deployments SET error_message = $2 WHERE id = $1",
		id, errMsg,
	)
	if err != nil {
		return fmt.Errorf("setting deployment error: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("deployment not found: %s", id)
	}
	return nil
}

// SetFinished sets the finished_at field of a deployment to now().
func (r *DeploymentRepository) SetFinished(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx,
		"UPDATE deployments SET finished_at = NOW() WHERE id = $1",
		id,
	)
	if err != nil {
		return fmt.Errorf("setting deployment finished_at: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("deployment not found: %s", id)
	}
	return nil
}

// GetLatestByProject returns the most recent deployments for a project, limited by count.
func (r *DeploymentRepository) GetLatestByProject(ctx context.Context, projectID string, limit int) ([]domain.Deployment, error) {
	query := `
		SELECT id, project_id, source, git_commit, git_message,
			docker_image, container_id, status, build_log, error_message,
			deployed_by, started_at, finished_at, created_at
		FROM deployments
		WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT $2`

	rows, err := r.pool.Query(ctx, query, projectID, limit)
	if err != nil {
		return nil, fmt.Errorf("getting latest deployments: %w", err)
	}
	defer rows.Close()

	var deployments []domain.Deployment
	for rows.Next() {
		d, err := scanDeployment(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("scanning latest deployment row: %w", err)
		}
		deployments = append(deployments, *d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating latest deployment rows: %w", err)
	}

	return deployments, nil
}

// RotateBuildLogs nullifies build_log for old deployments, keeping only the most recent ones.
func (r *DeploymentRepository) RotateBuildLogs(ctx context.Context, projectID string, keep int) error {
	query := `
		UPDATE deployments
		SET build_log = ''
		WHERE project_id = $1
			AND build_log != ''
			AND id NOT IN (
				SELECT id FROM deployments
				WHERE project_id = $1
				ORDER BY created_at DESC
				LIMIT $2
			)`

	_, err := r.pool.Exec(ctx, query, projectID, keep)
	if err != nil {
		return fmt.Errorf("rotating build logs: %w", err)
	}
	return nil
}
