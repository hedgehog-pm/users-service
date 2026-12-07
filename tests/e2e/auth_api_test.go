//go:build e2e

package e2e

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/users-service/internal/generated/api"
)

func (c Client) Register(t testing.TB, credentials generated.Credentials) generated.User {
	t.Helper()

	response, err := c.TryRegister(t.Context(), credentials)

	return response.RequireBody(t, http.StatusCreated, err)
}

func (c Client) TryRegister(ctx context.Context, credentials generated.Credentials) (Response[generated.User], error) {
	return request[generated.User](ctx, c, http.MethodPost, "/auth/register", credentials, nil)
}

func (c Client) Login(ctx context.Context, credentials generated.Credentials) (Response[struct{}], error) {
	return request[struct{}](ctx, c, http.MethodPost, "/auth/login", credentials, nil)
}

func (c Client) StartSession(t testing.TB, credentials generated.Credentials) Client {
	t.Helper()

	response, err := c.Login(t.Context(), credentials)
	response.RequireStatus(t, http.StatusNoContent, err)
	require.Len(t, response.Cookies, 1)

	c.cookie = response.Cookies[0]

	return c
}

func (c Client) SessionCookie() *http.Cookie {
	return c.cookie
}

func (c Client) Profile(ctx context.Context) (Response[generated.User], error) {
	return request[generated.User](ctx, c, http.MethodGet, "/users/me", nil, nil)
}

func (c Client) CheckSession(ctx context.Context) (Response[struct{}], error) {
	return request[struct{}](ctx, c, http.MethodGet, "/internal/auth/session", nil, nil)
}

func (c Client) CheckSessionWithUserID(ctx context.Context, userID int) (Response[struct{}], error) {
	return request[struct{}](ctx, c, http.MethodGet, "/internal/auth/session", nil, http.Header{
		"X-UserId": {strconv.Itoa(userID)},
	})
}

func (c Client) Logout(ctx context.Context) (Response[struct{}], error) {
	return request[struct{}](ctx, c, http.MethodPost, "/auth/logout", nil, nil)
}

func (c Client) LogoutFromOtherOrigin(ctx context.Context, origin string) (Response[struct{}], error) {
	return request[struct{}](ctx, c, http.MethodPost, "/auth/logout", nil, http.Header{
		"Origin":         {origin},
		"Sec-Fetch-Site": {"same-site"},
	})
}
