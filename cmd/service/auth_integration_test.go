package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hedgehog-pm/users-service/internal/api"
	"github.com/hedgehog-pm/users-service/internal/repository/user"
	"github.com/hedgehog-pm/users-service/internal/usecase"
)

func TestAuthenticationHTTP(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required")
	}

	ctx := t.Context()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(pool.Close)

	email := strings.ToLower(rand.Text()) + "@example.com"

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()

		if _, err := pool.Exec(ctx, "DELETE FROM users WHERE email=$1", email); err != nil {
			t.Error(err)
		}
	})

	tokens, err := usecase.NewTokens([]byte(strings.Repeat("k", 32)), "issuer", "audience", time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	store := user.NewPostgres(pool)

	usecase, err := usecase.NewAuth(store, store, tokens, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	server, err := api.New(usecase, tokens, "https://app.example.com")
	if err != nil {
		t.Fatal(err)
	}

	request := func(method, path, body, access, cookie string, status int) *httptest.ResponseRecorder {
		t.Helper()

		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Protection", "1")

		if access != "" {
			req.Header.Set("Authorization", "Bearer "+access)
		}

		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}

		response := httptest.NewRecorder()
		server.ServeHTTP(response, req)

		if response.Code != status {
			t.Fatalf("%s: status %d wanted %d", path, response.Code, status)
		}

		return response
	}
	body := `{"email":"` + email + `","password":"a long password 123"}`
	registered := request("POST", "/auth/register", body, "", "", 201)

	var profile struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(registered.Body.Bytes(), &profile); err != nil || profile.ID <= 0 {
		t.Fatalf("integer ID: %v", err)
	}

	login := request("POST", "/auth/login", body, "", "", 200)

	var pair struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &pair); err != nil {
		t.Fatal(err)
	}

	cookie, _, _ := strings.Cut(login.Header().Get("Set-Cookie"), ";")
	if !strings.HasPrefix(cookie, "refresh_token=") {
		t.Fatal("missing refresh cookie")
	}

	me := request("GET", "/users/me", "", pair.AccessToken, "", 200)
	if strings.Contains(me.Body.String(), "hash") || strings.Contains(me.Body.String(), "token") {
		t.Fatal("sensitive profile")
	}

	refreshed := request("POST", "/auth/refresh", "", "", cookie, 200)
	nextCookie, _, _ := strings.Cut(refreshed.Header().Get("Set-Cookie"), ";")

	request("POST", "/auth/refresh", "", "", cookie, 401)
	request("POST", "/auth/change-password", `{"current_password":"a long password 123","new_password":"another long password"}`, pair.AccessToken, "", 204)
	request("POST", "/auth/refresh", "", "", nextCookie, 401)
	request("POST", "/auth/logout", "", "", nextCookie, 204)
}
