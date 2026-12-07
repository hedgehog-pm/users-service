package domain

import (
	"net/mail"
	"strings"
	"time"
)

var (
	ErrInvalid     = NewError(CodeInvalidInput, "invalid input")
	ErrCredentials = NewError(CodeUnauthorized, "invalid credentials")
	ErrConflict    = NewError(CodeConflict, "email already registered")
	ErrNotFound    = NewError(CodeNotFound, "user not found")
)

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func NewUser(email string, createdAt time.Time) (User, error) {
	if len(email) > 254 || email != strings.ToLower(email) {
		return User{}, ErrInvalid
	}

	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return User{}, ErrInvalid
	}

	return User{
		Email:     email,
		CreatedAt: createdAt,
	}, nil
}

type Credentials struct {
	UserID       int
	PasswordHash string
}
