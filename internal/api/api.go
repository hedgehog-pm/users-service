package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/oapi-codegen/echo-v5-middleware"

	"github.com/hedgehog-pm/users-service/internal/domain"
	generated "github.com/hedgehog-pm/users-service/internal/generated/api/auth"
	"github.com/hedgehog-pm/users-service/internal/usecase/auth"
)

const cookieName = "refresh_token"

type API struct {
	auth   *auth.Auth
	tokens *auth.Tokens
	origin string
}

func New(usecase *auth.Auth, tokens *auth.Tokens, origin string) (http.Handler, error) {
	spec, err := generated.GetSpec()
	if err != nil {
		return nil, err
	}

	api := &API{auth: usecase, tokens: tokens, origin: origin}
	server := echo.New()
	server.HTTPErrorHandler = HTTPErrorHandler
	generated.RegisterHandlers(server.Group("", echomiddleware.OapiRequestValidator(spec)), generated.NewStrictHandler(api, nil))

	return api.protect(server), nil
}

func (a *API) Register(ctx context.Context, r generated.RegisterRequestObject) (generated.RegisterResponseObject, error) {
	user, err := a.auth.Register(ctx, r.Body.Email, r.Body.Password)
	if err != nil {
		return nil, err
	}

	return generated.Register201JSONResponse{ID: user.ID, Email: user.Email, CreatedAt: user.CreatedAt}, nil
}

func (a *API) Login(ctx context.Context, r generated.LoginRequestObject) (generated.LoginResponseObject, error) {
	pair, err := a.auth.Login(ctx, r.Body.Email, r.Body.Password)
	if err != nil {
		return nil, err
	}

	cookie := a.refreshHeader(pair.RefreshToken, pair.ExpiresAt)

	return generated.Login200JSONResponse{Body: generated.Pair{AccessToken: pair.AccessToken, TokenType: pair.TokenType}, Headers: generated.Login200ResponseHeaders{SetCookie: &cookie}}, nil
}

func cookieValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func (a *API) Refresh(ctx context.Context, r generated.RefreshRequestObject) (generated.RefreshResponseObject, error) {
	pair, err := a.auth.Refresh(ctx, cookieValue(r.Params.RefreshToken))
	if err != nil {
		return nil, err
	}

	cookie := a.refreshHeader(pair.RefreshToken, pair.ExpiresAt)

	return generated.Refresh200JSONResponse{Body: generated.Pair{AccessToken: pair.AccessToken, TokenType: pair.TokenType}, Headers: generated.Refresh200ResponseHeaders{SetCookie: &cookie}}, nil
}

func (a *API) Logout(ctx context.Context, r generated.LogoutRequestObject) (generated.LogoutResponseObject, error) {
	if err := a.auth.Logout(ctx, cookieValue(r.Params.RefreshToken)); err != nil {
		return nil, err
	}

	cookie := a.refreshHeader("", time.Unix(1, 0))

	return generated.Logout204Response{Headers: generated.Logout204ResponseHeaders{SetCookie: &cookie}}, nil
}

func (a *API) identity(header string) (int, error) {
	if !strings.HasPrefix(header, "Bearer ") {
		return 0, domain.ErrCredentials
	}

	return a.tokens.Verify(strings.TrimPrefix(header, "Bearer "))
}

func (a *API) Me(ctx context.Context, r generated.MeRequestObject) (generated.MeResponseObject, error) {
	id, err := a.identity(r.Params.Authorization)
	if err != nil {
		return nil, err
	}

	user, err := a.auth.Me(ctx, id)
	if err != nil {
		return nil, err
	}

	return generated.Me200JSONResponse{ID: user.ID, Email: user.Email, CreatedAt: user.CreatedAt}, nil
}

func (a *API) ChangePassword(ctx context.Context, r generated.ChangePasswordRequestObject) (generated.ChangePasswordResponseObject, error) {
	id, err := a.identity(r.Params.Authorization)
	if err != nil {
		return nil, err
	}

	if err := a.auth.ChangePassword(ctx, id, r.Body.CurrentPassword, r.Body.NewPassword); err != nil {
		return nil, err
	}

	cookie := a.refreshHeader("", time.Unix(1, 0))

	return generated.ChangePassword204Response{Headers: generated.ChangePassword204ResponseHeaders{SetCookie: &cookie}}, nil
}

func (a *API) refreshHeader(value string, expires time.Time) string {
	age := -1
	if value != "" {
		age = max(1, int(time.Until(expires).Seconds()))
	}

	cookie := http.Cookie{Name: cookieName, Value: value, Path: "/", HttpOnly: true, Secure: strings.HasPrefix(a.origin, "https://"), SameSite: http.SameSiteStrictMode, Expires: expires, MaxAge: age}

	return cookie.String()
}

func HTTPErrorHandler(ctx *echo.Context, err error) {
	status := http.StatusInternalServerError

	body := generated.Error{Code: "internal_error", Error: "internal error"}
	if problem, ok := errors.AsType[*domain.Error](err); ok {
		switch problem.Code {
		case domain.CodeInvalidInput:
			status = http.StatusBadRequest
		case domain.CodeNotFound:
			status = http.StatusNotFound
		case domain.CodeConflict:
			status = http.StatusConflict
		case domain.CodeUnauthorized:
			status = http.StatusUnauthorized
		case domain.CodeInternalError:
			status = http.StatusInternalServerError
		}

		if status < 500 {
			body = generated.Error{Code: string(problem.Code), Error: problem.Message}
		}
	} else if code := echo.StatusCode(err); code >= 400 && code < 500 {
		status = code
		body = generated.Error{Code: "invalid_input", Error: http.StatusText(code)}
	}

	if status >= 500 {
		slog.ErrorContext(ctx.Request().Context(), "request failed")
	}

	if err := ctx.JSON(status, body); err != nil {
		slog.WarnContext(ctx.Request().Context(), "response write failed")
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Warn("response write failed")
	}
}
