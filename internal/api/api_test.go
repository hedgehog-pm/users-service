package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hedgehog-pm/users-service/internal/usecase/auth"
)

func TestHTTPGuards(t *testing.T) {
	tokens, err := auth.NewTokens([]byte(strings.Repeat("k", 32)), "issuer", "audience", time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	api, err := New(nil, tokens, "https://app.example.com")
	if err != nil {
		t.Fatal(err)
	}

	for _, scenario := range []struct {
		method, path, origin, csrf, body string
		status                           int
	}{
		{"GET", "/users/me", "", "", "", 401},
		{"POST", "/auth/change-password", "", "1", "", 401},
		{"POST", "/auth/login", "https://evil.example.com", "1", "{}", 403},
		{"POST", "/auth/login", "https://app.example.com", "", "{}", 403},
		{"POST", "/auth/login", "", "1", "{} {}", 400},
		{"POST", "/auth/register", "", "1", "{\"unexpected\":1}", 400},
	} {
		request := httptest.NewRequestWithContext(t.Context(), scenario.method, scenario.path, strings.NewReader(scenario.body))
		request.Header.Set("Origin", scenario.origin)
		request.Header.Set("X-CSRF-Protection", scenario.csrf)
		request.Header.Set("Content-Type", "application/json")

		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)

		if response.Code != scenario.status {
			t.Fatalf("%s: got %d want %d", scenario.path, response.Code, scenario.status)
		}
	}
}

func TestRefreshCookie(t *testing.T) {
	for _, origin := range []string{"http://localhost:8081", "https://app.example.com"} {
		t.Run(origin, func(t *testing.T) {
			api := &API{origin: origin}

			for _, value := range []string{"secret", ""} {
				response := httptest.NewRecorder()
				response.Header().Set("Set-Cookie", api.refreshHeader(value, time.Now().Add(time.Hour)))

				result := response.Result()
				defer func() { _ = result.Body.Close() }()

				cookies := result.Cookies()
				if len(cookies) != 1 {
					t.Fatal("cookie missing")
				}

				cookie := cookies[0]
				if cookie.Name != "refresh_token" || cookie.Value != value || cookie.Secure != strings.HasPrefix(origin, "https://") || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" || cookie.Domain != "" {
					t.Fatalf("unexpected cookie: %v", cookie)
				}

				if value == "" && cookie.MaxAge != -1 {
					t.Fatal("cookie not deleted")
				}
			}
		})
	}
}

func TestRequestsAreNotRateLimited(t *testing.T) {
	api := &API{origin: "http://localhost:8081"}
	handler := api.protect(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))

	for range 20 {
		request := httptest.NewRequestWithContext(t.Context(), "POST", "/auth/refresh", nil)
		request.Header.Set("Origin", api.origin)
		request.Header.Set("X-CSRF-Protection", "1")

		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)

		if response.Code != http.StatusNoContent {
			t.Fatalf("unexpected status: %d", response.Code)
		}
	}
}
