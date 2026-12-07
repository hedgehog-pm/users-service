//go:build e2e

package e2e

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/users-service/internal/generated/api"
)

var credentials = generated.Credentials{
	Email:    "member@example.test",
	Password: "a long test password",
}

func TestSessions(t *testing.T) {
	api := StartPostgres(t).
		Migrate(t).
		StartRedis(t).
		StartService(t).
		API()
	user := api.Register(t, credentials)

	t.Run("login, identity and logout", func(t *testing.T) {
		session := api.StartSession(t, credentials)
		cookie := session.SessionCookie()
		assert.Equal(t, "session", cookie.Name)
		assert.NotEmpty(t, cookie.Value)
		assert.True(t, cookie.HttpOnly)
		assert.True(t, cookie.Secure)
		assert.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
		assert.InDelta(t, 30*24*60*60, cookie.MaxAge, 1)

		session.ExpectSession(t, user.ID)

		profile, err := session.Profile(t.Context())
		got := profile.RequireBody(t, http.StatusOK, err)
		assert.Equal(t, user.ID, got.ID)
		assert.Equal(t, user.Email, got.Email)

		loggedOut, err := session.Logout(t.Context())
		loggedOut.RequireStatus(t, http.StatusNoContent, err)
		require.Len(t, loggedOut.Cookies, 1)
		assert.Equal(t, cookie.Name, loggedOut.Cookies[0].Name)
		assert.Negative(t, loggedOut.Cookies[0].MaxAge)

		session.ExpectNoSession(t)
	})

	t.Run("invalid credentials and missing session", func(t *testing.T) {
		response, err := api.Login(t.Context(), generated.Credentials{
			Email:    credentials.Email,
			Password: "incorrect password",
		})
		response.RequireStatus(t, http.StatusUnauthorized, err)
		assert.Empty(t, response.Cookies)

		profile, err := api.Profile(t.Context())
		profile.RequireStatus(t, http.StatusUnauthorized, err)

		checked, err := api.CheckSessionWithUserID(t.Context(), user.ID)
		ExpectNoIdentity(t, http.StatusUnauthorized, checked, err)
	})

	t.Run("cross-origin logout is rejected", func(t *testing.T) {
		session := api.StartSession(t, credentials)

		logout, err := session.LogoutFromOtherOrigin(t.Context(), "https://other.example.test")
		logout.RequireStatus(t, http.StatusForbidden, err)

		session.ExpectSession(t, user.ID)
	})

	t.Run("login replaces only the current session", func(t *testing.T) {
		first := api.StartSession(t, credentials)
		second := api.StartSession(t, credentials)

		renewed := first.StartSession(t, credentials)
		assert.NotEqual(t, first.SessionCookie().Value, renewed.SessionCookie().Value)
		first.ExpectNoSession(t)
		renewed.ExpectSession(t, user.ID)
		second.ExpectSession(t, user.ID)
	})

	t.Run("bcrypt rejects passwords longer than 72 bytes", func(t *testing.T) {
		atLimit := generated.Credentials{
			Email:    "limit@example.test",
			Password: strings.Repeat("ж", 36),
		}
		registered := api.Register(t, atLimit)
		session := api.StartSession(t, atLimit)
		session.ExpectSession(t, registered.ID)

		overLimit := atLimit
		overLimit.Password += "a"

		rejectedLogin, err := api.Login(t.Context(), overLimit)
		rejectedLogin.RequireStatus(t, http.StatusUnauthorized, err)
		assert.Empty(t, rejectedLogin.Cookies)

		overLimit.Email = "over-limit@example.test"

		rejectedRegistration, err := api.TryRegister(t.Context(), overLimit)
		rejectedRegistration.RequireStatus(t, http.StatusBadRequest, err)
	})
}

func TestSessionExpiresDespiteActivity(t *testing.T) {
	const lifetimeSeconds = 3

	api := StartPostgres(t).
		Migrate(t).
		StartRedis(t).
		StartService(t, WithSessionTTLSeconds(lifetimeSeconds)).
		API()
	user := api.Register(t, credentials)
	session := api.StartSession(t, credentials)

	session.ExpectSession(t, user.ID)
	session.ExpectSessionExpires(t, (lifetimeSeconds+1)*time.Second)
}

func TestSessionsWhenRedisStops(t *testing.T) {
	service := StartPostgres(t).
		Migrate(t).
		StartRedis(t).
		StartService(t)

	api := service.API()
	api.Register(t, credentials)
	session := api.StartSession(t, credentials)

	service.StopRedis(t)

	checked, err := session.CheckSession(t.Context())
	ExpectNoIdentity(t, http.StatusInternalServerError, checked, err)

	failedLogin, err := api.Login(t.Context(), credentials)
	failedLogin.RequireStatus(t, http.StatusInternalServerError, err)
	assert.Empty(t, failedLogin.Cookies)
}
