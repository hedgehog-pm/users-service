package user

import (
	"context"
	"time"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

type Usecase struct {
	users     userRepository
	passwords passwordHasher
	sessions  sessionChecker
}

func New(users userRepository, passwords passwordHasher, sessions sessionChecker) *Usecase {
	return &Usecase{
		users:     users,
		passwords: passwords,
		sessions:  sessions,
	}
}

func (u *Usecase) Register(ctx context.Context, email, plainPassword string) (domain.User, error) {
	user, err := domain.NewUser(email, time.Now().UTC())
	if err != nil {
		return domain.User{}, err
	}

	password, err := domain.NewPassword(plainPassword)
	if err != nil {
		return domain.User{}, err
	}

	hash, err := u.passwords.Hash(password.Plaintext())
	if err != nil {
		return domain.User{}, err
	}

	return u.users.Create(ctx, user, hash)
}

func (u *Usecase) Me(ctx context.Context) (domain.User, error) {
	userID, err := u.sessions.Check(ctx)
	if err != nil {
		return domain.User{}, err
	}

	return u.users.User(ctx, userID)
}
