package session

import (
	"context"
	"time"
)

type Usecase struct {
	sessions sessionStore
}

func New(sessions sessionStore) *Usecase {
	return &Usecase{sessions: sessions}
}

func (u *Usecase) Check(ctx context.Context) (int, error) {
	return u.sessions.Current(ctx).AuthenticatedUser(time.Now())
}

func (u *Usecase) Revoke(ctx context.Context) error {
	return u.sessions.Revoke(ctx)
}
