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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hedgehog-pm/users-service/internal/api"
	"github.com/hedgehog-pm/users-service/internal/config"
	"github.com/hedgehog-pm/users-service/internal/repository/user"
	"github.com/hedgehog-pm/users-service/internal/usecase"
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

	tokens, err := usecase.NewTokens([]byte(config.JWTSecret), config.Issuer, config.Audience, config.AccessTTL)
	if err != nil {
		return err
	}

	store := user.NewPostgres(pool)

	auth, err := usecase.NewAuth(store, store, tokens, config.RefreshTTL)
	if err != nil {
		return err
	}

	handler, err := api.New(auth, tokens, config.Origin)
	if err != nil {
		return err
	}

	server := &http.Server{Addr: config.Address, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}

	result := make(chan error, 1)
	go func() { result <- server.ListenAndServe() }()

	select {
	case err := <-result:
		return err
	case <-ctx.Done():
	}

	shutdown, cancelShutdown := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelShutdown()

	if err := server.Shutdown(shutdown); err != nil {
		return errors.Join(err, server.Close())
	}

	if err := <-result; !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
