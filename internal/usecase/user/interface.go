package user

import (
	"context"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

type userRepository interface {
	Create(ctx context.Context, user domain.User, passwordHash string) (domain.User, error)
	User(ctx context.Context, userID int) (domain.User, error)
}

type passwordHasher interface {
	Hash(plain string) (string, error)
}

type sessionChecker interface {
	Check(ctx context.Context) (int, error)
}
