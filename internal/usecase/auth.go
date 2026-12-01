package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/hedgehog-pm/users-service/internal/domain"
)

type Auth struct {
	users      Users
	sessions   Sessions
	tokens     *Tokens
	refreshTTL time.Duration
	dummyHash  string
}

type Pair struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	RefreshToken string    `json:"-"`
	ExpiresAt    time.Time `json:"-"`
}

func NewAuth(users Users, sessions Sessions, tokens *Tokens, refreshTTL time.Duration) (*Auth, error) {
	if refreshTTL < time.Minute || refreshTTL > 90*24*time.Hour {
		return nil, errors.New("invalid refresh TTL")
	}

	return &Auth{users: users, sessions: sessions, tokens: tokens, refreshTTL: refreshTTL, dummyHash: hashPassword(rand.Text())}, nil
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 {
		return "", domain.ErrInvalid
	}

	return email, nil
}

func (a *Auth) Register(ctx context.Context, email, password string) (domain.User, error) {
	email, err := normalizeEmail(email)
	if err != nil || !validPassword(password) {
		return domain.User{}, domain.ErrInvalid
	}

	user := domain.User{Email: email, CreatedAt: time.Now().UTC()}

	return a.users.Create(ctx, user, hashPassword(password))
}

func (a *Auth) Login(ctx context.Context, email, password string) (Pair, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	credentials, err := a.users.Credentials(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		checkPassword(password, a.dummyHash)
		return Pair{}, domain.ErrCredentials
	}

	if err != nil {
		return Pair{}, err
	}

	if !checkPassword(password, credentials.PasswordHash) {
		return Pair{}, domain.ErrCredentials
	}

	pair, session, err := a.newPair(credentials.UserID)
	if err != nil {
		return Pair{}, err
	}

	if err := a.sessions.Open(ctx, session, credentials.PasswordHash); err != nil {
		return Pair{}, err
	}

	return pair, nil
}

func (a *Auth) newPair(userID int) (Pair, domain.Session, error) {
	raw := make([]byte, 32)
	rand.Read(raw)
	refresh := base64.RawURLEncoding.EncodeToString(raw)
	expiry := time.Now().Add(a.refreshTTL)
	access, err := a.tokens.Issue(userID)

	return Pair{AccessToken: access, TokenType: "Bearer", RefreshToken: refresh, ExpiresAt: expiry}, domain.Session{UserID: userID, TokenHash: tokenHash(refresh), ExpiresAt: expiry}, err
}

func tokenHash(raw string) []byte { hash := sha256.Sum256([]byte(raw)); return hash[:] }

func validRefresh(raw string) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	return err == nil && len(decoded) == 32
}

func (a *Auth) Refresh(ctx context.Context, raw string) (Pair, error) {
	if !validRefresh(raw) {
		return Pair{}, domain.ErrSession
	}

	pair, session, err := a.newPair(0)
	if err != nil {
		return Pair{}, err
	}

	userID, err := a.sessions.Rotate(ctx, tokenHash(raw), session)
	if err != nil {
		return Pair{}, err
	}

	pair.AccessToken, err = a.tokens.Issue(userID)

	return pair, err
}

func (a *Auth) Logout(ctx context.Context, raw string) error {
	if !validRefresh(raw) {
		return nil
	}

	return a.sessions.Revoke(ctx, tokenHash(raw))
}

func (a *Auth) Me(ctx context.Context, userID int) (domain.User, error) {
	return a.users.User(ctx, userID)
}

func (a *Auth) ChangePassword(ctx context.Context, userID int, current, next string) error {
	if !validPassword(next) {
		return domain.ErrInvalid
	}

	user, err := a.users.User(ctx, userID)
	if err != nil {
		return err
	}

	credentials, err := a.users.Credentials(ctx, user.Email)
	if err != nil {
		return err
	}

	if !checkPassword(current, credentials.PasswordHash) {
		return domain.ErrCredentials
	}

	return a.users.ChangePassword(ctx, userID, credentials.PasswordHash, hashPassword(next))
}
