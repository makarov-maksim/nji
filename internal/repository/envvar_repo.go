package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"lp.ag-media.ru/internal/domain"
)

// EnvVarRepository предоставляет методы для работы с таблицей env_vars.
type EnvVarRepository struct {
	pool *pgxpool.Pool
}

func NewEnvVarRepository(pool *pgxpool.Pool) *EnvVarRepository {
	return &EnvVarRepository{pool: pool}
}

// ListByProject возвращает все переменные окружения проекта (с зашифрованными значениями).
func (r *EnvVarRepository) ListByProject(ctx context.Context, projectID string) ([]domain.EnvVar, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, project_id, key, encrypted_value, nonce, is_build_arg, created_at, updated_at
		 FROM env_vars WHERE project_id = $1
		 ORDER BY key`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("envvar list by project: %w", err)
	}
	defer rows.Close()

	var vars []domain.EnvVar
	for rows.Next() {
		var v domain.EnvVar
		if err := rows.Scan(&v.ID, &v.ProjectID, &v.Key, &v.EncryptedValue, &v.Nonce, &v.IsBuildArg, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, fmt.Errorf("envvar scan: %w", err)
		}
		vars = append(vars, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("envvar rows: %w", err)
	}
	return vars, nil
}

// Upsert вставляет или обновляет переменную окружения проекта.
func (r *EnvVarRepository) Upsert(ctx context.Context, projectID, key string, encryptedValue, nonce []byte, isBuildArg bool) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO env_vars (project_id, key, encrypted_value, nonce, is_build_arg)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (project_id, key) DO UPDATE
		 SET encrypted_value = EXCLUDED.encrypted_value,
		     nonce = EXCLUDED.nonce,
		     is_build_arg = EXCLUDED.is_build_arg,
		     updated_at = now()`,
		projectID, key, encryptedValue, nonce, isBuildArg,
	)
	if err != nil {
		return fmt.Errorf("envvar upsert: %w", err)
	}
	return nil
}

// Delete удаляет переменную окружения проекта по ключу.
func (r *EnvVarRepository) Delete(ctx context.Context, projectID, key string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM env_vars WHERE project_id = $1 AND key = $2`,
		projectID, key,
	)
	if err != nil {
		return fmt.Errorf("envvar delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("env var not found")
	}
	return nil
}

// DeleteAllByProject удаляет все переменные окружения проекта.
func (r *EnvVarRepository) DeleteAllByProject(ctx context.Context, projectID string) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM env_vars WHERE project_id = $1`,
		projectID,
	)
	if err != nil {
		return fmt.Errorf("envvar delete all by project: %w", err)
	}
	return nil
}
