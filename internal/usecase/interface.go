package usecase

import (
	"context"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

type Users interface {
	Create(context.Context, domain.User, string) (domain.User, error)
	Credentials(context.Context, string) (domain.Credentials, error)
	User(context.Context, int) (domain.User, error)
	ChangePassword(context.Context, int, string, string) error
}

type Sessions interface {
	Open(context.Context, domain.Session, string) error
	Rotate(context.Context, []byte, domain.Session) (int, error)
	Revoke(context.Context, []byte) error
}
