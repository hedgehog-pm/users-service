package login

import (
	"context"
	"errors"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

type Usecase struct {
	credentials credentialsReader
	passwords   passwordVerifier
	sessions    sessionWriter
}

func New(credentials credentialsReader, passwords passwordVerifier, sessions sessionWriter) *Usecase {
	return &Usecase{
		credentials: credentials,
		passwords:   passwords,
		sessions:    sessions,
	}
}

func (u *Usecase) Do(ctx context.Context, email, plainPassword string) error {
	credentials, err := u.credentials.Credentials(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrCredentials
	}

	if err != nil {
		return err
	}

	if !u.passwords.Verify(plainPassword, credentials.PasswordHash) {
		return domain.ErrCredentials
	}

	return u.sessions.Renew(ctx, credentials.UserID)
}
