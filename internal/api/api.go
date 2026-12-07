package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	echomiddleware "github.com/oapi-codegen/echo-v5-middleware"

	apimiddleware "github.com/hedgehog-pm/users-service/internal/api/middleware"
	"github.com/hedgehog-pm/users-service/internal/domain"
	generated "github.com/hedgehog-pm/users-service/internal/generated/api"
	publicapi "github.com/hedgehog-pm/users-service/internal/generated/api/public"
	"github.com/hedgehog-pm/users-service/internal/usecase/login"
	"github.com/hedgehog-pm/users-service/internal/usecase/session"
	"github.com/hedgehog-pm/users-service/internal/usecase/user"
)

type API struct {
	login    *login.Usecase
	users    *user.Usecase
	sessions *session.Usecase
}

func New(
	login *login.Usecase,
	users *user.Usecase,
	sessions *session.Usecase,
	sessionManager *scs.SessionManager,
	origin string,
) (http.Handler, error) {
	sessionSpec, err := generated.GetSpec()
	if err != nil {
		return nil, err
	}

	publicSpec, err := publicapi.GetSpec()
	if err != nil {
		return nil, err
	}

	crossOrigin := http.NewCrossOriginProtection()
	if err := crossOrigin.AddTrustedOrigin(origin); err != nil {
		return nil, err
	}

	crossOrigin.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, r, http.StatusForbidden, generated.Error{
			Code:  "forbidden",
			Error: "cross-origin request",
		})
	}))

	sessionManager.Cookie.Secure = strings.HasPrefix(origin, "https://")
	sessionManager.Cookie.SameSite = http.SameSiteStrictMode
	sessionManager.ErrorFunc = func(w http.ResponseWriter, r *http.Request, _ error) {
		slog.ErrorContext(r.Context(), "session storage operation failed")
		writeJSON(w, r, http.StatusInternalServerError, generated.Error{
			Code:  "internal_error",
			Error: "internal error",
		})
	}

	api := &API{
		login:    login,
		users:    users,
		sessions: sessions,
	}
	server := echo.New()
	server.HTTPErrorHandler = HTTPErrorHandler

	server.Use(
		apimiddleware.NoStore(),
		middleware.SecureWithConfig(middleware.SecureConfig{ContentTypeNosniff: "nosniff"}),
		echo.WrapMiddleware(crossOrigin.Handler),
		middleware.BodyLimit(8*1024),
		middleware.ContextTimeout(10*time.Second),
	)

	publicRoutes := server.Group("", echomiddleware.OapiRequestValidator(publicSpec))
	publicapi.RegisterHandlers(publicRoutes, publicapi.NewStrictHandler(api, nil))

	sessionRoutes := server.Group(
		"",
		echomiddleware.OapiRequestValidator(sessionSpec),
		echo.WrapMiddleware(sessionManager.LoadAndSave),
	)
	generated.RegisterHandlers(sessionRoutes, generated.NewStrictHandler(api, nil))

	return server, nil
}

func (a *API) Register(ctx context.Context, r publicapi.RegisterRequestObject) (publicapi.RegisterResponseObject, error) {
	user, err := a.users.Register(ctx, r.Body.Email, r.Body.Password)
	if err != nil {
		return nil, err
	}

	return publicapi.Register201JSONResponse{
		ID:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (a *API) Login(ctx context.Context, r generated.LoginRequestObject) (generated.LoginResponseObject, error) {
	if err := a.login.Do(ctx, r.Body.Email, r.Body.Password); err != nil {
		return nil, err
	}

	return generated.Login204Response{}, nil
}

func (a *API) Logout(ctx context.Context, _ generated.LogoutRequestObject) (generated.LogoutResponseObject, error) {
	if err := a.sessions.Revoke(ctx); err != nil {
		return nil, err
	}

	return generated.Logout204Response{}, nil
}

func (a *API) Me(ctx context.Context, _ generated.MeRequestObject) (generated.MeResponseObject, error) {
	user, err := a.users.Me(ctx)
	if err != nil {
		return nil, err
	}

	return generated.Me200JSONResponse{
		ID:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (a *API) CheckSession(
	ctx context.Context,
	_ generated.CheckSessionRequestObject,
) (generated.CheckSessionResponseObject, error) {
	userID, err := a.sessions.Check(ctx)
	if err != nil {
		return nil, err
	}

	return generated.CheckSession204Response{
		Headers: generated.CheckSession204ResponseHeaders{XUserID: strconv.Itoa(userID)},
	}, nil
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

func writeJSON(w http.ResponseWriter, r *http.Request, status int, value generated.Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.WarnContext(r.Context(), "response write failed")
	}
}
