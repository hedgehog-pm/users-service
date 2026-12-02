package domain

import (
	"time"
)

var (
	ErrInvalid     = NewError(CodeInvalidInput, "invalid input")
	ErrCredentials = NewError(CodeUnauthorized, "invalid credentials")
	ErrConflict    = NewError(CodeConflict, "email already registered")
	ErrSession     = NewError(CodeUnauthorized, "invalid session")
	ErrNotFound    = NewError(CodeNotFound, "user not found")
)

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Credentials struct {
	UserID       int
	PasswordHash string
}

type Session struct {
	UserID    int
	TokenHash []byte
	ExpiresAt time.Time
}
