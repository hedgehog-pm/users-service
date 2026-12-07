package login

import (
	"context"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

type credentialsReader interface {
	Credentials(ctx context.Context, email string) (domain.Credentials, error)
}

type passwordVerifier interface {
	Verify(plain, hash string) bool
}

type sessionWriter interface {
	Renew(ctx context.Context, userID int) error
}
