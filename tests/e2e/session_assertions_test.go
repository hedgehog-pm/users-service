//go:build e2e

package e2e

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func (c Client) ExpectSession(t testing.TB, userID int) {
	t.Helper()

	response, err := c.CheckSession(t.Context())
	response.RequireStatus(t, http.StatusNoContent, err)
	assert.Equal(t, strconv.Itoa(userID), response.Header.Get("X-UserId"))
}

func (c Client) ExpectNoSession(t testing.TB) {
	t.Helper()

	response, err := c.CheckSession(t.Context())
	ExpectNoIdentity(t, http.StatusUnauthorized, response, err)
}

func (c Client) ExpectSessionExpires(t testing.TB, timeout time.Duration) {
	t.Helper()

	assert.EventuallyWithT(t, func(collect *assert.CollectT) {
		response, err := c.CheckSession(t.Context())
		assert.NoError(collect, err)
		assert.Equal(collect, http.StatusUnauthorized, response.StatusCode)
		assert.Empty(collect, response.Header.Get("X-UserId"))
	}, timeout, 100*time.Millisecond)
}

func ExpectNoIdentity(t testing.TB, status int, response Response[struct{}], err error) {
	t.Helper()

	response.RequireStatus(t, status, err)
	assert.Empty(t, response.Header.Get("X-UserId"))
}
