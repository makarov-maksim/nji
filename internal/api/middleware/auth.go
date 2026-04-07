package middleware

import (
	"context"
	"net/http"
	"strings"

	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/service"
)

// contextKey — тип для ключей контекста, избегает коллизий.
type contextKey string

const userContextKey contextKey = "auth_user"

// UserFromContext извлекает пользователя из контекста запроса.
func UserFromContext(ctx context.Context) *domain.User {
	u, ok := ctx.Value(userContextKey).(*domain.User)
	if !ok {
		return nil
	}
	return u
}

// RequireAuth — middleware, который требует аутентификации.
// Проверяет cookie nji_session или заголовок Authorization: Bearer njikey_...
func RequireAuth(authService *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var (
				user domain.User
				err  error
			)

			// 1. Проверяем API-ключ в заголовке Authorization
			if authHeader := r.Header.Get("Authorization"); authHeader != "" {
				if token, ok := strings.CutPrefix(authHeader, "Bearer "); ok && strings.HasPrefix(token, "njikey_") {
					user, err = authService.ValidateAPIKey(r.Context(), token)
					if err != nil {
						http.Error(w, `{"error":{"code":"unauthorized","message":"invalid api key"}}`, http.StatusUnauthorized)
						return
					}
					ctx := context.WithValue(r.Context(), userContextKey, &user)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}

			// 2. Проверяем cookie сессии
			cookie, cookieErr := r.Cookie("nji_session")
			if cookieErr != nil {
				http.Error(w, `{"error":{"code":"unauthorized","message":"authentication required"}}`, http.StatusUnauthorized)
				return
			}

			user, err = authService.ValidateSession(r.Context(), cookie.Value)
			if err != nil {
				http.Error(w, `{"error":{"code":"unauthorized","message":"invalid or expired session"}}`, http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, &user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
