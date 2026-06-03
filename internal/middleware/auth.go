// Package middleware provides HTTP middleware for auth, logging, recovery, CORS, and chaining.
package middleware

import (
	"context"
	"net/http"

	"github.com/Dev-Pradeep-NS/todo-api/internal/auth"
	"github.com/Dev-Pradeep-NS/todo-api/internal/utils"
)

type contextKey string

const userIDKey contextKey = "userID"

// RequireAuth wraps handlers that need a valid JWT in the Authorization header.
// On success it stores the user ID in the request context for downstream handlers.
func RequireAuth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := auth.ValidateToken(r.Header.Get("Authorization"), jwtSecret)
			if err != nil {
				utils.WriteError(w, http.StatusUnauthorized, "invalid token")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext returns the authenticated user ID set by RequireAuth.
func UserIDFromContext(ctx context.Context) (uint, bool) {
	id, ok := ctx.Value(userIDKey).(uint)
	return id, ok
}
