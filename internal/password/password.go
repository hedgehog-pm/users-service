package password

import (
	"golang.org/x/crypto/bcrypt"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

type Hasher struct{}

func (Hasher) Hash(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func (Hasher) Verify(plain, hash string) bool {
	return len(plain) <= domain.MaxPasswordBytes &&
		bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
