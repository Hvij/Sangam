package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/sangam/sangam/backend/internal/auth"
)

// RequireCSRF enforces double-submit CSRF for cookie sessions on unsafe methods.
// Bearer-authenticated requests are exempt.
func RequireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isSafeMethod(r.Method) {
			next.ServeHTTP(w, r)
			return
		}
		if u, ok := UserFromContext(r.Context()); ok && u.AuthMethod == "bearer" {
			next.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie(auth.CSRFCookieName)
		header := strings.TrimSpace(r.Header.Get("X-CSRF-Token"))
		if err != nil || cookie.Value == "" || header == "" || cookie.Value != header {
			WriteProblem(w, r, http.StatusForbidden, "csrf-invalid", "CSRF validation failed", "Missing or mismatched CSRF token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// EnforceTokenScope blocks write operations for read_only bearer tokens.
func EnforceTokenScope(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isSafeMethod(r.Method) {
			next.ServeHTTP(w, r)
			return
		}
		if u, ok := UserFromContext(r.Context()); ok && u.AuthMethod == "bearer" && u.TokenScope == "read_only" {
			WriteProblem(w, r, http.StatusForbidden, "forbidden", "Token scope is read-only", "This token cannot perform write operations")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

// SetCSRFCookie writes the double-submit CSRF cookie.
func SetCSRFCookie(w http.ResponseWriter, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CSRFCookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: false,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int((12 * time.Hour).Seconds()),
	})
}
