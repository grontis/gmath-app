package middleware

import (
	"net/http"

	"github.com/grontis/gmath-api/internal/httputil"
)

// InternalAuth returns a middleware that validates the X-Internal-Secret header.
// Used exclusively for /internal/ routes called by AWS Lambda functions.
// The secret is captured at startup from config.InternalSecret.
//
// Security note: if secret is empty at startup, this middleware will accept any
// request with an empty X-Internal-Secret header. main.go logs a startup warning
// in that case. Phase D can add a hard exit on empty secret in production.
func InternalAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Internal-Secret") != secret {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing or invalid X-Internal-Secret")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
