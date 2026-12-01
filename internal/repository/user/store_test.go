package user

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

func TestPostgresSessions(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is required; use a dedicated migrated database")
	}

	ctx := t.Context()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(pool.Close)
	store := NewPostgres(pool)
	user := domain.User{Email: strings.ToLower(rand.Text()) + "@example.com", CreatedAt: time.Now().UTC()}

	user, err = store.Create(ctx, user, "old-hash")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()

		if _, err := pool.Exec(cleanup, "DELETE FROM users WHERE id=$1", user.ID); err != nil {
			t.Error(err)
		}
	})

	duplicate := user

	duplicate.ID = 0
	if _, err := store.Create(ctx, duplicate, "hash"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate: %v", err)
	}

	credentials, err := store.Credentials(ctx, user.Email)
	if err != nil || credentials.PasswordHash != "old-hash" {
		t.Fatalf("credentials: %v", err)
	}

	old := sha256.Sum256([]byte(rand.Text()))

	session := domain.Session{UserID: user.ID, TokenHash: old[:], ExpiresAt: time.Now().Add(time.Hour)}
	if err := store.Open(ctx, session, "old-hash"); err != nil {
		t.Fatal(err)
	}

	var workers sync.WaitGroup

	results := make(chan error, 2)
	winners := make(chan []byte, 2)

	for range 2 {
		workers.Go(func() {
			next := sha256.Sum256([]byte(rand.Text()))

			id, err := store.Rotate(ctx, old[:], domain.Session{TokenHash: next[:], ExpiresAt: time.Now().Add(time.Hour)})
			if err == nil && id == user.ID {
				winners <- next[:]
			}

			results <- err
		})
	}

	workers.Wait()
	close(results)
	close(winners)

	successes := 0

	for err := range results {
		if err == nil {
			successes++
		} else if !errors.Is(err, domain.ErrSession) {
			t.Fatal(err)
		}
	}

	if successes != 1 {
		t.Fatalf("rotation winners: %d", successes)
	}

	active := <-winners

	if err := store.ChangePassword(ctx, user.ID, "old-hash", "new-hash"); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Rotate(ctx, active, session); !errors.Is(err, domain.ErrSession) {
		t.Fatalf("session survived password change: %v", err)
	}

	if err := store.Open(ctx, session, "old-hash"); !errors.Is(err, domain.ErrCredentials) {
		t.Fatalf("stale login: %v", err)
	}

	session.TokenHash = old[:]
	if err := store.Open(ctx, session, "new-hash"); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := store.Revoke(ctx, old[:]); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := store.Rotate(ctx, old[:], session); !errors.Is(err, domain.ErrSession) {
		t.Fatalf("revoked: %v", err)
	}

	expired := sha256.Sum256([]byte(rand.Text()))
	session.TokenHash = expired[:]

	session.ExpiresAt = time.Now().Add(-time.Second)
	if err := store.Open(ctx, session, "new-hash"); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Rotate(ctx, expired[:], session); !errors.Is(err, domain.ErrSession) {
		t.Fatalf("expired: %v", err)
	}
}
