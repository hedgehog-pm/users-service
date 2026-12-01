package user

import (
	"context"
	stdsql "database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	"github.com/hedgehog-pm/users-service/internal/domain"
	queries "github.com/hedgehog-pm/users-service/internal/generated/bob/user"
	"github.com/hedgehog-pm/users-service/internal/storage/postgres"
)

type Postgres struct {
	pool         *pgxpool.Pool
	transactions *postgres.Transactor
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool, transactions: postgres.NewTransactor(pool)}
}

func (s *Postgres) Credentials(ctx context.Context, email string) (domain.Credentials, error) {
	q := queries.GetCredentials(email)

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.Credentials{}, postgres.MapError(ctx, err)
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, s.pool), q.Scanner, sql, args...)
	if errors.Is(err, stdsql.ErrNoRows) {
		return domain.Credentials{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Credentials{}, postgres.MapError(ctx, err)
	}

	return domain.Credentials{UserID: row.UserID, PasswordHash: row.PasswordHash}, nil
}

func (s *Postgres) User(ctx context.Context, id int) (domain.User, error) {
	q := queries.GetUser(id)

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.User{}, postgres.MapError(ctx, err)
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, s.pool), q.Scanner, sql, args...)
	if errors.Is(err, stdsql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.User{}, postgres.MapError(ctx, err)
	}

	return domain.User{ID: row.ID, Email: row.Email, CreatedAt: row.CreatedAt}, nil
}

func (s *Postgres) lockCredentials(ctx context.Context, id int) (string, error) {
	q := queries.LockCredentials(id)

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return "", postgres.MapError(ctx, err)
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, s.pool), q.Scanner, sql, args...)
	if errors.Is(err, stdsql.ErrNoRows) {
		return "", domain.ErrCredentials
	}

	if err != nil {
		return "", postgres.MapError(ctx, err)
	}

	return row, nil
}

func (s *Postgres) Rotate(ctx context.Context, oldHash []byte, next domain.Session) (int, error) {
	q := queries.RotateSession(next.TokenHash, next.ExpiresAt, oldHash)

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return 0, postgres.MapError(ctx, err)
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, s.pool), q.Scanner, sql, args...)
	if errors.Is(err, stdsql.ErrNoRows) {
		return 0, domain.ErrSession
	}

	if err != nil {
		return 0, postgres.MapError(ctx, err)
	}

	return row, nil
}

func (s *Postgres) createUser(ctx context.Context, user domain.User) (int, error) {
	q := queries.CreateUser([]queries.CreateUser_Group44{{Email: user.Email, CreatedAt: user.CreatedAt}})

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return 0, postgres.MapError(ctx, err)
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, s.pool), q.Scanner, sql, args...)
	if errors.Is(err, stdsql.ErrNoRows) {
		return 0, domain.ErrInternalServerError
	}

	if err != nil {
		return 0, postgres.MapError(ctx, err)
	}

	return row, nil
}

func (s *Postgres) createCredentials(ctx context.Context, id int, hash string) error {
	q := queries.CreateCredentials([]queries.CreateCredentials_Group61{{UserID: id, PasswordHash: hash}})

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return postgres.MapError(ctx, err)
	}

	_, err = postgres.Executor(ctx, s.pool).Exec(ctx, sql, args...)
	if err != nil {
		return postgres.MapError(ctx, err)
	}

	return nil
}

func (s *Postgres) openSession(ctx context.Context, session domain.Session) error {
	q := queries.OpenSession([]queries.OpenSession_Group60{{TokenHash: session.TokenHash, UserID: session.UserID, ExpiresAt: session.ExpiresAt}})

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return postgres.MapError(ctx, err)
	}

	_, err = postgres.Executor(ctx, s.pool).Exec(ctx, sql, args...)
	if err != nil {
		return postgres.MapError(ctx, err)
	}

	return nil
}

func (s *Postgres) Revoke(ctx context.Context, hash []byte) error {
	q := queries.RevokeSession(hash)

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return postgres.MapError(ctx, err)
	}

	_, err = postgres.Executor(ctx, s.pool).Exec(ctx, sql, args...)
	if err != nil {
		return postgres.MapError(ctx, err)
	}

	return nil
}

func (s *Postgres) updatePassword(ctx context.Context, id int, previous, next string) error {
	q := queries.ChangePassword(next, id, previous)

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return postgres.MapError(ctx, err)
	}

	result, err := postgres.Executor(ctx, s.pool).Exec(ctx, sql, args...)
	if err != nil {
		return postgres.MapError(ctx, err)
	}

	if result.RowsAffected() != 1 {
		return domain.ErrCredentials
	}

	return nil
}

func (s *Postgres) revokeUserSessions(ctx context.Context, id int) error {
	q := queries.RevokeUserSessions(id)

	sql, args, err := bob.Build(ctx, q)
	if err != nil {
		return postgres.MapError(ctx, err)
	}

	_, err = postgres.Executor(ctx, s.pool).Exec(ctx, sql, args...)
	if err != nil {
		return postgres.MapError(ctx, err)
	}

	return nil
}

func (s *Postgres) Create(ctx context.Context, user domain.User, hash string) (domain.User, error) {
	err := s.transactions.InTx(ctx, func(ctx context.Context) error {
		id, err := s.createUser(ctx, user)
		if err != nil {
			return err
		}

		user.ID = id

		return s.createCredentials(ctx, id, hash)
	})

	return user, err
}

func (s *Postgres) Open(ctx context.Context, session domain.Session, expected string) error {
	return s.transactions.InTx(ctx, func(ctx context.Context) error {
		hash, err := s.lockCredentials(ctx, session.UserID)
		if err != nil {
			return err
		}

		if hash != expected {
			return domain.ErrCredentials
		}

		return s.openSession(ctx, session)
	})
}

func (s *Postgres) ChangePassword(ctx context.Context, id int, previous, next string) error {
	return s.transactions.InTx(ctx, func(ctx context.Context) error {
		if err := s.updatePassword(ctx, id, previous, next); err != nil {
			return err
		}

		return s.revokeUserSessions(ctx, id)
	})
}
