package usecase

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	minPasswordRunes = 12
	maxPasswordBytes = 1024
	argonMemoryKiB   = 64 * 1024
	argonIterations  = 3
	argonParallelism = 1
	saltBytes        = 16
	keyBytes         = 32
)

var passwordPrefix = fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$", argon2.Version, argonMemoryKiB, argonIterations, argonParallelism)

func validPassword(password string) bool {
	return utf8.ValidString(password) && utf8.RuneCountInString(password) >= minPasswordRunes && len(password) <= maxPasswordBytes
}

func hashPassword(password string) string {
	salt := make([]byte, saltBytes)
	rand.Read(salt)
	key := argon2.IDKey([]byte(password), salt, argonIterations, argonMemoryKiB, argonParallelism, keyBytes)

	return passwordPrefix + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key)
}

func checkPassword(password, encoded string) bool {
	if !strings.HasPrefix(encoded, passwordPrefix) || len(password) > maxPasswordBytes {
		return false
	}

	parts := strings.Split(strings.TrimPrefix(encoded, passwordPrefix), "$")
	if len(parts) != 2 {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[0])
	if err != nil || len(salt) != saltBytes {
		return false
	}

	want, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil || len(want) != keyBytes {
		return false
	}

	got := argon2.IDKey([]byte(password), salt, argonIterations, argonMemoryKiB, argonParallelism, keyBytes)

	return subtle.ConstantTimeCompare(got, want) == 1
}
