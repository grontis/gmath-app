package middleware

import (
	"context"
	"net/http"

	"github.com/grontis/gmath-api/internal/httputil"
)

type contextKey string

const userIDKey contextKey = "userId"

// Auth reads X-User-Id and injects it into context.
// Returns 401 with JSON error envelope if the header is absent.
func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid := r.Header.Get("X-User-Id")
		if uid == "" {
			httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing X-User-Id")
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, uid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// UserIDFromContext retrieves the user ID injected by Auth middleware.
// Returns "" if not present (should not happen on authenticated routes).
func UserIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(userIDKey).(string)
	return v
}
