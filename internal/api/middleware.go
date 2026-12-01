package api

import (
	"context"
	"net/http"
	"time"
)

func (a *API) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")

		if !a.authorize(w, r) {
			return
		}

		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, 8192)
			// Exact Origin plus a custom header prevents cookie-based cross-site requests.
			if origin := r.Header.Get("Origin"); (origin != "" && origin != a.origin) || r.Header.Get("X-CSRF-Protection") != "1" {
				writeJSON(w, http.StatusForbidden, map[string]string{"code": "csrf_rejected", "error": "invalid CSRF protection"})
				return
			}
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *API) authorize(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path != "/users/me" && r.URL.Path != "/auth/change-password" {
		return true
	}

	if _, err := a.identity(r.Header.Get("Authorization")); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"code": "unauthorized", "error": "invalid credentials"})
		return false
	}

	return true
}
