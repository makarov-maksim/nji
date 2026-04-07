package service

import (
	"context"
	"fmt"

	"lp.ag-media.ru/internal/crypto"
	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/repository"
)

// EnvVarService предоставляет бизнес-логику для работы с переменными окружения.
type EnvVarService struct {
	repo      *repository.EnvVarRepository
	encryptor *crypto.Encryptor
}

func NewEnvVarService(repo *repository.EnvVarRepository, encryptor *crypto.Encryptor) *EnvVarService {
	return &EnvVarService{repo: repo, encryptor: encryptor}
}

// List возвращает список переменных окружения проекта без значений.
func (s *EnvVarService) List(ctx context.Context, projectID string) ([]domain.EnvVarEntry, error) {
	vars, err := s.repo.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("envvar service list: %w", err)
	}

	entries := make([]domain.EnvVarEntry, 0, len(vars))
	for _, v := range vars {
		entries = append(entries, domain.EnvVarEntry{
			Key:        v.Key,
			IsBuildArg: v.IsBuildArg,
		})
	}
	return entries, nil
}

// BulkSet шифрует и сохраняет (upsert) набор переменных окружения проекта.
func (s *EnvVarService) BulkSet(ctx context.Context, projectID string, entries []domain.EnvVarEntry) error {
	for _, e := range entries {
		ciphertext, nonce, err := s.encryptor.Encrypt([]byte(e.Value))
		if err != nil {
			return fmt.Errorf("envvar service encrypt %q: %w", e.Key, err)
		}
		if err := s.repo.Upsert(ctx, projectID, e.Key, ciphertext, nonce, e.IsBuildArg); err != nil {
			return fmt.Errorf("envvar service upsert %q: %w", e.Key, err)
		}
	}
	return nil
}

// Delete удаляет переменную окружения проекта по ключу.
func (s *EnvVarService) Delete(ctx context.Context, projectID, key string) error {
	if err := s.repo.Delete(ctx, projectID, key); err != nil {
		return fmt.Errorf("envvar service delete: %w", err)
	}
	return nil
}

// GetDecrypted возвращает все переменные окружения проекта с расшифрованными значениями.
// Предназначен для deploy-пайплайна.
func (s *EnvVarService) GetDecrypted(ctx context.Context, projectID string) ([]domain.EnvVarEntry, error) {
	vars, err := s.repo.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("envvar service get decrypted: %w", err)
	}

	entries := make([]domain.EnvVarEntry, 0, len(vars))
	for _, v := range vars {
		plaintext, err := s.encryptor.Decrypt(v.EncryptedValue, v.Nonce)
		if err != nil {
			return nil, fmt.Errorf("envvar service decrypt %q: %w", v.Key, err)
		}
		entries = append(entries, domain.EnvVarEntry{
			Key:        v.Key,
			Value:      string(plaintext),
			IsBuildArg: v.IsBuildArg,
		})
	}
	return entries, nil
}

// GetDecryptedBuildArgs возвращает только build-arg переменные с расшифрованными значениями.
func (s *EnvVarService) GetDecryptedBuildArgs(ctx context.Context, projectID string) ([]domain.EnvVarEntry, error) {
	vars, err := s.repo.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("envvar service get decrypted build args: %w", err)
	}

	entries := make([]domain.EnvVarEntry, 0)
	for _, v := range vars {
		if !v.IsBuildArg {
			continue
		}
		plaintext, err := s.encryptor.Decrypt(v.EncryptedValue, v.Nonce)
		if err != nil {
			return nil, fmt.Errorf("envvar service decrypt build arg %q: %w", v.Key, err)
		}
		entries = append(entries, domain.EnvVarEntry{
			Key:        v.Key,
			Value:      string(plaintext),
			IsBuildArg: v.IsBuildArg,
		})
	}
	return entries, nil
}
