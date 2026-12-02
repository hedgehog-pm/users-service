package usecase

import (
	"crypto/rand"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

type Tokens struct {
	key              []byte
	issuer, audience string
	ttl              time.Duration
}

func NewTokens(key []byte, issuer, audience string, ttl time.Duration) (*Tokens, error) {
	if len(key) < 32 || issuer == "" || audience == "" || ttl < time.Second || ttl > time.Hour {
		return nil, errors.New("invalid JWT configuration")
	}

	return &Tokens{key: append([]byte(nil), key...), issuer: issuer, audience: audience, ttl: ttl}, nil
}

func (t *Tokens) Issue(userID int) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{Subject: strconv.Itoa(userID), Issuer: t.issuer, Audience: jwt.ClaimStrings{t.audience}, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(t.ttl)), ID: rand.Text()}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.key)
}

func (t *Tokens) Verify(raw string) (int, error) {
	claims := &jwt.RegisteredClaims{}

	token, err := jwt.ParseWithClaims(raw, claims, func(_ *jwt.Token) (any, error) { return t.key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(t.issuer), jwt.WithAudience(t.audience), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || !token.Valid {
		return 0, domain.ErrCredentials
	}

	id, err := strconv.Atoi(claims.Subject)
	if err != nil || id <= 0 || id > 2147483647 {
		return 0, domain.ErrCredentials
	}

	return id, nil
}
