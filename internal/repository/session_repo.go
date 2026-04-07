package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// sessionEntry хранит данные сессии в памяти.
type sessionEntry struct {
	UserID    string
	ExpiresAt time.Time
}

// SessionRepository — in-memory хранилище сессий.
type SessionRepository struct {
	sessions sync.Map
}

func NewSessionRepository() *SessionRepository {
	return &SessionRepository{}
}

// Create создаёт новую сессию и возвращает токен.
func (r *SessionRepository) Create(_ context.Context, userID string, ttl time.Duration) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("session token generate: %w", err)
	}
	token := hex.EncodeToString(b)

	r.sessions.Store(token, sessionEntry{
		UserID:    userID,
		ExpiresAt: time.Now().Add(ttl),
	})
	return token, nil
}

// GetUserID возвращает ID пользователя по токену; ошибка если сессия не найдена или истекла.
func (r *SessionRepository) GetUserID(_ context.Context, token string) (string, error) {
	val, ok := r.sessions.Load(token)
	if !ok {
		return "", fmt.Errorf("session not found")
	}
	entry := val.(sessionEntry)
	if time.Now().After(entry.ExpiresAt) {
		r.sessions.Delete(token)
		return "", fmt.Errorf("session expired")
	}
	return entry.UserID, nil
}

// Delete удаляет сессию по токену.
func (r *SessionRepository) Delete(_ context.Context, token string) error {
	r.sessions.Delete(token)
	return nil
}
