package domain

import "unicode/utf8"

const (
	minPasswordRunes = 12
	MaxPasswordBytes = 72
)

type Password struct {
	plain string
}

func NewPassword(value string) (Password, error) {
	if len(value) > MaxPasswordBytes || !utf8.ValidString(value) || utf8.RuneCountInString(value) < minPasswordRunes {
		return Password{}, ErrInvalid
	}

	return Password{plain: value}, nil
}

func (p Password) Plaintext() string {
	return p.plain
}
