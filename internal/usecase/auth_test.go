package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

type memoryStore struct {
	user     domain.User
	hash     string
	sessions map[string]domain.Session
}

func (s *memoryStore) Create(_ context.Context, u domain.User, h string) (domain.User, error) {
	if s.user.Email == u.Email {
		return domain.User{}, domain.ErrConflict
	}

	u.ID = 1
	s.user = u
	s.hash = h

	return u, nil
}

func (s *memoryStore) Credentials(_ context.Context, email string) (domain.Credentials, error) {
	if s.user.Email != email {
		return domain.Credentials{}, domain.ErrNotFound
	}

	return domain.Credentials{UserID: s.user.ID, PasswordHash: s.hash}, nil
}

func (s *memoryStore) User(_ context.Context, id int) (domain.User, error) {
	if s.user.ID != id {
		return domain.User{}, domain.ErrNotFound
	}

	return s.user, nil
}

func (s *memoryStore) ChangePassword(_ context.Context, _ int, old, next string) error {
	if s.hash != old {
		return domain.ErrCredentials
	}

	s.hash = next
	clear(s.sessions)

	return nil
}

func (s *memoryStore) Open(_ context.Context, session domain.Session, hash string) error {
	if hash != s.hash {
		return domain.ErrCredentials
	}

	s.sessions[string(session.TokenHash)] = session

	return nil
}

func (s *memoryStore) Rotate(_ context.Context, old []byte, next domain.Session) (int, error) {
	previous, ok := s.sessions[string(old)]
	if !ok || !time.Now().Before(previous.ExpiresAt) {
		return 0, domain.ErrSession
	}

	delete(s.sessions, string(old))

	next.UserID = previous.UserID
	s.sessions[string(next.TokenHash)] = next

	return next.UserID, nil
}

func (s *memoryStore) Revoke(_ context.Context, hash []byte) error {
	delete(s.sessions, string(hash))
	return nil
}

func TestAuthLifecycle(t *testing.T) {
	ctx := t.Context()
	store := &memoryStore{sessions: make(map[string]domain.Session)}

	tokens, err := NewTokens([]byte(strings.Repeat("k", 32)), "issuer", "audience", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	auth, err := NewAuth(store, store, tokens, 30*24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	password := "a long password 123"
	for _, input := range []struct{ email, password string }{{"bad", password}, {"u@example.com", "short"}, {"Display <u@example.com>", password}} {
		if _, err := auth.Register(ctx, input.email, input.password); !errors.Is(err, domain.ErrInvalid) {
			t.Fatalf("invalid registration: %v", err)
		}
	}

	user, err := auth.Register(ctx, "User@Example.com", password)
	if err != nil || user.Email != "user@example.com" || store.hash == password {
		t.Fatalf("register: %v", err)
	}

	if _, err := auth.Register(ctx, "USER@example.COM", password); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate: %v", err)
	}

	for _, email := range []string{"user@example.com", "missing@example.com"} {
		if _, err := auth.Login(ctx, email, "wrong"); !errors.Is(err, domain.ErrCredentials) {
			t.Fatalf("login: %v", err)
		}
	}

	pair, err := auth.Login(ctx, "USER@example.com", password)
	if err != nil {
		t.Fatal(err)
	}

	id, err := tokens.Verify(pair.AccessToken)
	if err != nil || id != user.ID {
		t.Fatalf("access: %v", err)
	}

	if _, err := auth.Me(ctx, id); err != nil {
		t.Fatal(err)
	}

	rotated, err := auth.Refresh(ctx, pair.RefreshToken)
	if err != nil || rotated.RefreshToken == pair.RefreshToken {
		t.Fatalf("refresh: %v", err)
	}

	if _, err := auth.Refresh(ctx, pair.RefreshToken); !errors.Is(err, domain.ErrSession) {
		t.Fatalf("replay: %v", err)
	}

	for range 2 {
		if err := auth.Logout(ctx, rotated.RefreshToken); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := auth.Refresh(ctx, rotated.RefreshToken); !errors.Is(err, domain.ErrSession) {
		t.Fatalf("logout: %v", err)
	}

	first, err := auth.Login(ctx, user.Email, password)
	if err != nil {
		t.Fatal(err)
	}

	second, err := auth.Login(ctx, user.Email, password)
	if err != nil {
		t.Fatal(err)
	}

	if err := auth.ChangePassword(ctx, id, "wrong", "another password 123"); !errors.Is(err, domain.ErrCredentials) {
		t.Fatalf("password: %v", err)
	}

	if err := auth.ChangePassword(ctx, id, password, "short"); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("password validation: %v", err)
	}

	if err := auth.ChangePassword(ctx, id, password, "another password 123"); err != nil {
		t.Fatal(err)
	}

	for _, pair := range []Pair{first, second} {
		if _, err := auth.Refresh(ctx, pair.RefreshToken); !errors.Is(err, domain.ErrSession) {
			t.Fatalf("revocation: %v", err)
		}
	}

	if _, err := auth.Login(ctx, user.Email, password); !errors.Is(err, domain.ErrCredentials) {
		t.Fatalf("old password: %v", err)
	}

	final, err := auth.Login(ctx, user.Email, "another password 123")
	if err != nil {
		t.Fatal(err)
	}

	hash := string(tokenHash(final.RefreshToken))
	session := store.sessions[hash]
	session.ExpiresAt = time.Now().Add(-time.Second)
	store.sessions[hash] = session

	if _, err := auth.Refresh(ctx, final.RefreshToken); !errors.Is(err, domain.ErrSession) {
		t.Fatalf("expired: %v", err)
	}
}

func TestTokenValidation(t *testing.T) {
	key := []byte(strings.Repeat("k", 32))

	tokens, err := NewTokens(key, "issuer", "audience", time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	for _, scenario := range []string{"expired", "issuer", "audience", "algorithm", "subject", "no_expiry", "signature"} {
		t.Run(scenario, func(t *testing.T) {
			claims := jwt.RegisteredClaims{Subject: "1", Issuer: "issuer", Audience: jwt.ClaimStrings{"audience"}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute))}
			method := jwt.SigningMethodHS256
			signingKey := key

			switch scenario {
			case "expired":
				claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
			case "issuer":
				claims.Issuer = "other"
			case "audience":
				claims.Audience = jwt.ClaimStrings{"other"}
			case "algorithm":
				method = jwt.SigningMethodHS384
			case "subject":
				claims.Subject = ""
			case "no_expiry":
				claims.ExpiresAt = nil
			case "signature":
				signingKey = []byte(strings.Repeat("x", 32))
			}

			raw, err := jwt.NewWithClaims(method, claims).SignedString(signingKey)
			if err != nil {
				t.Fatal(err)
			}

			if _, err := tokens.Verify(raw); !errors.Is(err, domain.ErrCredentials) {
				t.Fatalf("accepted %s", scenario)
			}
		})
	}
}

func TestPasswordHash(t *testing.T) {
	hash := hashPassword("long password")
	if !checkPassword("long password", hash) || checkPassword("other", hash) || checkPassword("x", "$argon2id$bad") {
		t.Fatal("password comparison failed")
	}

	if hash == hashPassword("long password") {
		t.Fatal("salt reused")
	}
}
