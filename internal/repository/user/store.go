package user

import (
	"context"
	stdsql "database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	"github.com/hedgehog-pm/users-service/internal/domain"
	queries "github.com/hedgehog-pm/users-service/internal/generated/bob"
	"github.com/hedgehog-pm/users-service/internal/storage/postgres"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (s *Postgres) Credentials(ctx context.Context, email string) (domain.Credentials, error) {
	q := queries.GetCredentials(email)

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.Credentials{}, postgres.MapError(ctx, err)
	}

	row, err := pgxscan.One(ctx, s.pool, q.Scanner, sql, args...)
	if errors.Is(err, stdsql.ErrNoRows) {
		return domain.Credentials{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Credentials{}, postgres.MapError(ctx, err)
	}

	return domain.Credentials{UserID: row.ID, PasswordHash: row.PasswordHash}, nil
}

func (s *Postgres) User(ctx context.Context, id int) (domain.User, error) {
	q := queries.GetUser(id)

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.User{}, postgres.MapError(ctx, err)
	}

	row, err := pgxscan.One(ctx, s.pool, q.Scanner, sql, args...)
	if errors.Is(err, stdsql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.User{}, postgres.MapError(ctx, err)
	}

	return domain.User{ID: row.ID, Email: row.Email, CreatedAt: row.CreatedAt}, nil
}

func (s *Postgres) Create(ctx context.Context, user domain.User, hash string) (domain.User, error) {
	q := queries.CreateUser(user.Email, hash, user.CreatedAt)

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.User{}, postgres.MapError(ctx, err)
	}

	id, err := pgxscan.One(ctx, s.pool, q.Scanner, sql, args...)
	if errors.Is(err, stdsql.ErrNoRows) {
		return domain.User{}, domain.ErrInternalServerError
	}

	if err != nil {
		return domain.User{}, postgres.MapError(ctx, err)
	}

	user.ID = id

	return user, nil
}
