package http

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	appauth "taskflow/backend/internal/auth"
	"taskflow/backend/internal/service"
)

type contextKey string

const userContextKey contextKey = "auth_user"

type AuthUser struct {
	UserID string
	Email  string
}

func authMiddleware(tokens *appauth.TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authorization := r.Header.Get("Authorization")
			if !strings.HasPrefix(authorization, "Bearer ") {
				handleError(w, service.UnauthorizedError{})
				return
			}

			token := strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer "))
			claims, err := tokens.Parse(token)
			if err != nil {
				handleError(w, service.UnauthorizedError{})
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, AuthUser{UserID: claims.UserID, Email: claims.Email})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func loggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			wrapped := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(wrapped, r)

			attrs := []any{
				"method", r.Method,
				"path", r.URL.Path,
				"status", wrapped.status,
				"duration_ms", time.Since(start).Milliseconds(),
			}
			if user, ok := CurrentUser(r.Context()); ok {
				attrs = append(attrs, "user_id", user.UserID)
			}
			logger.Info("request complete", attrs...)
		})
	}
}

func CurrentUser(ctx context.Context) (AuthUser, bool) {
	user, ok := ctx.Value(userContextKey).(AuthUser)
	return user, ok
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(statusCode int) {
	w.status = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}
