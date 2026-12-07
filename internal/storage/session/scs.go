package session

import (
	"context"

	"github.com/alexedwards/scs/v2"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

const userIDKey = "user_id"

type SCS struct {
	manager *scs.SessionManager
}

func NewSCS(manager *scs.SessionManager) *SCS {
	return &SCS{manager: manager}
}

func (s *SCS) Renew(ctx context.Context, userID int) error {
	if err := s.manager.RenewToken(ctx); err != nil {
		return err
	}

	s.manager.Put(ctx, userIDKey, userID)

	return nil
}

func (s *SCS) Current(ctx context.Context) domain.Session {
	return domain.RestoreSession(
		s.manager.GetInt(ctx, userIDKey),
		s.manager.Deadline(ctx),
	)
}

func (s *SCS) Revoke(ctx context.Context) error {
	return s.manager.Destroy(ctx)
}
