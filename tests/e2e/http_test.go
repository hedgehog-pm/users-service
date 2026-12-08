//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type Client struct {
	url    string
	http   *http.Client
	cookie *http.Cookie
}

type Response[T any] struct {
	StatusCode int
	Header     http.Header
	Cookies    []*http.Cookie
	body       []byte
}

func (r Response[T]) RequireStatus(t testing.TB, status int, err error) {
	t.Helper()

	require.NoError(t, err)
	require.Equal(t, status, r.StatusCode, "%s", r.body)
}

func (r Response[T]) RequireBody(t testing.TB, status int, err error) T {
	t.Helper()

	r.RequireStatus(t, status, err)

	var value T
	require.NoError(t, json.Unmarshal(r.body, &value))

	return value
}

func request[T any](
	ctx context.Context,
	client Client,
	method, path string,
	body any,
	headers http.Header,
) (Response[T], error) {
	var content io.Reader

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return Response[T]{}, fmt.Errorf("encode %s %s: %w", method, path, err)
		}

		content = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, client.url+path, content)
	if err != nil {
		return Response[T]{}, fmt.Errorf("prepare %s %s: %w", method, path, err)
	}

	if headers != nil {
		req.Header = headers
	}

	if content != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if client.cookie != nil {
		req.AddCookie(client.cookie)
	}

	response, err := client.http.Do(req)
	if err != nil {
		return Response[T]{}, fmt.Errorf("send %s %s: %w", method, path, err)
	}

	defer func() { _ = response.Body.Close() }()

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return Response[T]{}, fmt.Errorf("read %s %s response: %w", method, path, err)
	}

	return Response[T]{
		StatusCode: response.StatusCode,
		Header:     response.Header,
		Cookies:    response.Cookies(),
		body:       data,
	}, nil
}
