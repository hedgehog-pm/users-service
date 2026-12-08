package domain

import "time"

type Session struct {
	userID    int
	expiresAt time.Time
}

func RestoreSession(userID int, expiresAt time.Time) Session {
	return Session{
		userID:    userID,
		expiresAt: expiresAt,
	}
}

func (s Session) AuthenticatedUser(now time.Time) (int, error) {
	if s.userID <= 0 || !now.Before(s.expiresAt) {
		return 0, ErrCredentials
	}

	return s.userID, nil
}
