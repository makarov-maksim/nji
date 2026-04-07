package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/repository"
)

const (
	apiKeyPrefix    = "njikey_"
	apiKeyRandBytes = 16 // 16 байт = 32 hex-символа
	apiKeyPrefixLen = 8  // длина prefix для поиска в БД
)

// AuthService реализует логику аутентификации: сессии, API-ключи, bcrypt.
type AuthService struct {
	userRepo    *repository.UserRepository
	apiKeyRepo  *repository.APIKeyRepository
	sessionRepo *repository.SessionRepository
	sessionTTL  time.Duration
	bcryptCost  int
}

func NewAuthService(
	userRepo *repository.UserRepository,
	apiKeyRepo *repository.APIKeyRepository,
	sessionRepo *repository.SessionRepository,
	sessionTTL time.Duration,
	bcryptCost int,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		apiKeyRepo:  apiKeyRepo,
		sessionRepo: sessionRepo,
		sessionTTL:  sessionTTL,
		bcryptCost:  bcryptCost,
	}
}

// Login проверяет пароль и создаёт сессию.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", fmt.Errorf("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", fmt.Errorf("invalid credentials")
	}

	token, err := s.sessionRepo.Create(ctx, user.ID, s.sessionTTL)
	if err != nil {
		return "", fmt.Errorf("login create session: %w", err)
	}
	return token, nil
}

// Logout удаляет сессию.
func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.sessionRepo.Delete(ctx, token)
}

// ValidateSession проверяет токен сессии и возвращает пользователя.
func (s *AuthService) ValidateSession(ctx context.Context, token string) (domain.User, error) {
	userID, err := s.sessionRepo.GetUserID(ctx, token)
	if err != nil {
		return domain.User{}, fmt.Errorf("invalid session: %w", err)
	}
	return s.userRepo.GetByID(ctx, userID)
}

// ValidateAPIKey проверяет rawKey формата "njikey_<32chars>".
// Prefix = первые 8 символов после "njikey_", хеш SHA-256 сравнивается с БД.
func (s *AuthService) ValidateAPIKey(ctx context.Context, rawKey string) (domain.User, error) {
	if !strings.HasPrefix(rawKey, apiKeyPrefix) {
		return domain.User{}, fmt.Errorf("invalid api key format")
	}

	keyBody := strings.TrimPrefix(rawKey, apiKeyPrefix)
	if len(keyBody) < apiKeyPrefixLen {
		return domain.User{}, fmt.Errorf("invalid api key format")
	}

	prefix := keyBody[:apiKeyPrefixLen]

	apiKey, err := s.apiKeyRepo.GetByPrefix(ctx, prefix)
	if err != nil {
		return domain.User{}, fmt.Errorf("invalid api key")
	}

	// Проверка срока действия
	if apiKey.ExpiresAt != nil && time.Now().After(*apiKey.ExpiresAt) {
		return domain.User{}, fmt.Errorf("api key expired")
	}

	// SHA-256 хеш для сравнения
	hash := sha256.Sum256([]byte(rawKey))
	hashHex := hex.EncodeToString(hash[:])

	if hashHex != apiKey.KeyHash {
		return domain.User{}, fmt.Errorf("invalid api key")
	}

	// Обновляем время последнего использования (не блокируем основной поток)
	go func() {
		_ = s.apiKeyRepo.UpdateLastUsed(context.Background(), apiKey.ID)
	}()

	return s.userRepo.GetByID(ctx, apiKey.UserID)
}

// CreateAPIKey генерирует новый API-ключ и сохраняет его хеш в БД.
// Возвращает plainKey (который пользователь увидит один раз) и запись APIKey.
func (s *AuthService) CreateAPIKey(ctx context.Context, userID, name string) (string, domain.APIKey, error) {
	// Генерируем случайную часть ключа
	b := make([]byte, apiKeyRandBytes)
	if _, err := rand.Read(b); err != nil {
		return "", domain.APIKey{}, fmt.Errorf("generate api key: %w", err)
	}
	keyBody := hex.EncodeToString(b) // 32 hex-символа
	plainKey := apiKeyPrefix + keyBody
	prefix := keyBody[:apiKeyPrefixLen]

	// SHA-256 хеш для хранения
	hash := sha256.Sum256([]byte(plainKey))
	hashHex := hex.EncodeToString(hash[:])

	apiKey, err := s.apiKeyRepo.Create(ctx, userID, name, hashHex, prefix)
	if err != nil {
		return "", domain.APIKey{}, fmt.Errorf("create api key: %w", err)
	}

	return plainKey, apiKey, nil
}

// RevokeAPIKey удаляет API-ключ.
func (s *AuthService) RevokeAPIKey(ctx context.Context, id string) error {
	return s.apiKeyRepo.Delete(ctx, id)
}

// ListAPIKeys возвращает все API-ключи пользователя.
func (s *AuthService) ListAPIKeys(ctx context.Context, userID string) ([]domain.APIKey, error) {
	return s.apiKeyRepo.ListByUser(ctx, userID)
}

// HashPassword хеширует пароль bcrypt-ом (вспомогательный метод для seed/register).
func (s *AuthService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// ListUsers возвращает всех пользователей.
func (s *AuthService) ListUsers(ctx context.Context) ([]domain.User, error) {
	return s.userRepo.List(ctx)
}

// CreateUser создаёт нового пользователя.
func (s *AuthService) CreateUser(ctx context.Context, email, password, role string) (domain.User, error) {
	if email == "" || password == "" {
		return domain.User{}, fmt.Errorf("email and password are required")
	}
	if role == "" {
		role = domain.RoleAdmin
	}
	hash, err := s.HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}
	return s.userRepo.Create(ctx, email, hash, role)
}

// ChangePassword меняет пароль пользователя.
func (s *AuthService) ChangePassword(ctx context.Context, userID, newPassword string) error {
	if len(newPassword) < 6 {
		return fmt.Errorf("password must be at least 6 characters")
	}
	hash, err := s.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.userRepo.UpdatePassword(ctx, userID, hash)
}

// DeleteUser удаляет пользователя.
func (s *AuthService) DeleteUser(ctx context.Context, userID string) error {
	return s.userRepo.Delete(ctx, userID)
}
