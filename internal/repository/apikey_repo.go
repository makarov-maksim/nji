package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lp.ag-media.ru/internal/domain"
)

// APIKeyRepository предоставляет методы для работы с таблицей api_keys.
type APIKeyRepository struct {
	pool *pgxpool.Pool
}

func NewAPIKeyRepository(pool *pgxpool.Pool) *APIKeyRepository {
	return &APIKeyRepository{pool: pool}
}

// Create создаёт новый API-ключ.
func (r *APIKeyRepository) Create(ctx context.Context, userID, name, keyHash, prefix string) (domain.APIKey, error) {
	var k domain.APIKey
	err := r.pool.QueryRow(ctx,
		`INSERT INTO api_keys (user_id, name, key_hash, prefix)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, user_id, name, key_hash, prefix, last_used, expires_at, created_at`,
		userID, name, keyHash, prefix,
	).Scan(&k.ID, &k.UserID, &k.Name, &k.KeyHash, &k.Prefix, &k.LastUsed, &k.ExpiresAt, &k.CreatedAt)
	if err != nil {
		return k, fmt.Errorf("apikey create: %w", err)
	}
	return k, nil
}

// GetByPrefix возвращает API-ключ по префиксу.
func (r *APIKeyRepository) GetByPrefix(ctx context.Context, prefix string) (domain.APIKey, error) {
	var k domain.APIKey
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, name, key_hash, prefix, last_used, expires_at, created_at
		 FROM api_keys WHERE prefix = $1`,
		prefix,
	).Scan(&k.ID, &k.UserID, &k.Name, &k.KeyHash, &k.Prefix, &k.LastUsed, &k.ExpiresAt, &k.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return k, fmt.Errorf("api key not found: %w", err)
		}
		return k, fmt.Errorf("apikey get by prefix: %w", err)
	}
	return k, nil
}

// ListByUser возвращает все API-ключи пользователя.
func (r *APIKeyRepository) ListByUser(ctx context.Context, userID string) ([]domain.APIKey, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, name, key_hash, prefix, last_used, expires_at, created_at
		 FROM api_keys WHERE user_id = $1
		 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("apikey list by user: %w", err)
	}
	defer rows.Close()

	var keys []domain.APIKey
	for rows.Next() {
		var k domain.APIKey
		if err := rows.Scan(&k.ID, &k.UserID, &k.Name, &k.KeyHash, &k.Prefix, &k.LastUsed, &k.ExpiresAt, &k.CreatedAt); err != nil {
			return nil, fmt.Errorf("apikey scan: %w", err)
		}
		keys = append(keys, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("apikey rows: %w", err)
	}
	return keys, nil
}

// Delete удаляет API-ключ по ID.
func (r *APIKeyRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM api_keys WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("apikey delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("api key not found")
	}
	return nil
}

// UpdateLastUsed обновляет время последнего использования ключа.
func (r *APIKeyRepository) UpdateLastUsed(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE api_keys SET last_used = now() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("apikey update last_used: %w", err)
	}
	return nil
}
