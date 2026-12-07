package postgres

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

func MapError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}

	if _, ok := errors.AsType[*domain.Error](err); ok {
		return err
	}

	if pgerr, ok := errors.AsType[*pgconn.PgError](err); ok && pgerr.Code == "23505" {
		return domain.ErrConflict
	}

	slog.ErrorContext(ctx, "database operation failed")

	return domain.ErrInternalServerError
}
