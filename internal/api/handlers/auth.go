package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"lp.ag-media.ru/internal/api/middleware"
	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/service"
)

// AuthHandler содержит HTTP-обработчики аутентификации.
type AuthHandler struct {
	authService *service.AuthService
	sessionTTL  time.Duration
}

func NewAuthHandler(authService *service.AuthService, sessionTTL time.Duration) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		sessionTTL:  sessionTTL,
	}
}

// loginRequest — тело запроса POST /api/auth/login.
type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// userResponse — представление пользователя в ответе (без пароля).
type userResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// createKeyRequest — тело запроса POST /api/v1/api-keys.
type createKeyRequest struct {
	Name string `json:"name"`
}

// createKeyResponse — ответ с plainKey (показывается один раз).
type createKeyResponse struct {
	Key    string     `json:"key"`
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Prefix string     `json:"prefix"`
	CreatedAt string  `json:"created_at"`
}

// Login обрабатывает POST /api/auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "email and password are required")
		return
	}

	token, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "invalid credentials")
		return
	}

	// Устанавливаем HttpOnly cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "nji_session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(h.sessionTTL.Seconds()),
	})

	// Возвращаем информацию о пользователе
	user, err := h.authService.ValidateSession(r.Context(), token)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal", "session validation failed")
		return
	}

	respondJSON(w, http.StatusOK, userResponse{
		ID:        user.ID,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
		UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
	})
}

// Logout обрабатывает POST /api/auth/logout.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("nji_session")
	if err == nil {
		_ = h.authService.Logout(r.Context(), cookie.Value)
	}

	// Удаляем cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "nji_session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})

	respondJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

// Me обрабатывает GET /api/auth/me.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}

	respondJSON(w, http.StatusOK, userResponse{
		ID:        user.ID,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
		UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
	})
}

// ListAPIKeys обрабатывает GET /api/v1/api-keys.
func (h *AuthHandler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}

	keys, err := h.authService.ListAPIKeys(r.Context(), user.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal", "failed to list api keys")
		return
	}

	// Никогда не возвращаем null — пустой массив
	if keys == nil {
		keys = make([]domain.APIKey, 0)
	}

	respondJSON(w, http.StatusOK, keys)
}

// CreateAPIKey обрабатывает POST /api/v1/api-keys.
func (h *AuthHandler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}

	var req createKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "name is required")
		return
	}

	plainKey, apiKey, err := h.authService.CreateAPIKey(r.Context(), user.ID, req.Name)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal", "failed to create api key")
		return
	}

	respondJSON(w, http.StatusCreated, createKeyResponse{
		Key:       plainKey,
		ID:        apiKey.ID,
		Name:      apiKey.Name,
		Prefix:    apiKey.Prefix,
		CreatedAt: apiKey.CreatedAt.Format(time.RFC3339),
	})
}

// RevokeAPIKey обрабатывает DELETE /api/v1/api-keys/{id}.
func (h *AuthHandler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}

	keyID := chi.URLParam(r, "id")
	if keyID == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "key id is required")
		return
	}

	if err := h.authService.RevokeAPIKey(r.Context(), keyID); err != nil {
		respondError(w, http.StatusNotFound, "not_found", "api key not found")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "api key revoked"})
}

// ListUsers возвращает список всех пользователей.
func (h *AuthHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.authService.ListUsers(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal", "failed to list users")
		return
	}
	if users == nil {
		users = []domain.User{}
	}
	respondJSON(w, http.StatusOK, users)
}

// CreateUser создаёт нового пользователя.
func (h *AuthHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "email and password are required")
		return
	}
	if len(req.Password) < 6 {
		respondError(w, http.StatusBadRequest, "bad_request", "password must be at least 6 characters")
		return
	}

	user, err := h.authService.CreateUser(r.Context(), req.Email, req.Password, req.Role)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			respondError(w, http.StatusConflict, "conflict", "user with this email already exists")
			return
		}
		respondError(w, http.StatusInternalServerError, "internal", "failed to create user")
		return
	}

	respondJSON(w, http.StatusCreated, userResponse{
		ID:        user.ID,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
		UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
	})
}

// ChangePassword меняет пароль пользователя.
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "user id is required")
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	if len(req.Password) < 6 {
		respondError(w, http.StatusBadRequest, "bad_request", "password must be at least 6 characters")
		return
	}

	if err := h.authService.ChangePassword(r.Context(), userID, req.Password); err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", "user not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "internal", "failed to change password")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "password changed"})
}

// DeleteUser удаляет пользователя.
func (h *AuthHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		respondError(w, http.StatusBadRequest, "bad_request", "user id is required")
		return
	}

	// Не позволяем удалить самого себя
	currentUser := middleware.UserFromContext(r.Context())
	if currentUser != nil && currentUser.ID == userID {
		respondError(w, http.StatusBadRequest, "bad_request", "cannot delete yourself")
		return
	}

	if err := h.authService.DeleteUser(r.Context(), userID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "not_found", "user not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "internal", "failed to delete user")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "user deleted"})
}
