package session

import (
	"context"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

type sessionStore interface {
	Current(ctx context.Context) domain.Session
	Revoke(ctx context.Context) error
}
