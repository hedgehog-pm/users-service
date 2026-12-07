package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alexedwards/scs/goredisstore"
	"github.com/alexedwards/scs/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/hedgehog-pm/users-service/internal/api"
	"github.com/hedgehog-pm/users-service/internal/config"
	"github.com/hedgehog-pm/users-service/internal/password"
	userrepo "github.com/hedgehog-pm/users-service/internal/repository/user"
	sessionstore "github.com/hedgehog-pm/users-service/internal/storage/session"
	"github.com/hedgehog-pm/users-service/internal/usecase/login"
	"github.com/hedgehog-pm/users-service/internal/usecase/session"
	"github.com/hedgehog-pm/users-service/internal/usecase/user"
)

func main() {
	if err := run(); err != nil {
		slog.Error("service stopped with an error")
		os.Exit(1)
	}
}

func run() error {
	config, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, config.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := pool.Ping(startup); err != nil {
		return err
	}

	redisOptions, err := redis.ParseURL(config.RedisURL)
	if err != nil {
		return errors.New("invalid REDIS_URL")
	}

	redisOptions.ContextTimeoutEnabled = true

	redisClient := redis.NewClient(redisOptions)
	defer func() {
		if err := redisClient.Close(); err != nil {
			slog.WarnContext(ctx, "close redis client failed")
		}
	}()

	if err := redisClient.Ping(startup).Err(); err != nil {
		return err
	}

	users := userrepo.NewPostgres(pool)
	passwords := password.Hasher{}

	sessionManager := scs.New()
	sessionManager.Store = goredisstore.New(redisClient)
	sessionManager.Lifetime = time.Duration(config.SessionTTLSeconds) * time.Second
	sessionManager.HashTokenInStore = true

	sessionStorage := sessionstore.NewSCS(sessionManager)
	sessions := session.New(sessionStorage)

	handler, err := api.New(
		login.New(users, passwords, sessionStorage),
		user.New(users, passwords, sessions),
		sessions,
		sessionManager,
		config.Origin,
	)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              config.Address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16384,
	}

	return serve(ctx, server)
}

func serve(ctx context.Context, server *http.Server) error {
	result := make(chan error, 1)
	go func() { result <- server.ListenAndServe() }()

	select {
	case err := <-result:
		return err
	case <-ctx.Done():
	}

	shutdown, cancelShutdown := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancelShutdown()

	if err := server.Shutdown(shutdown); err != nil {
		return errors.Join(err, server.Close())
	}

	if err := <-result; !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
