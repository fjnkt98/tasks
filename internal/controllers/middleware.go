package controllers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/fjnkt98/tasks/internal/usecases"
)

func NewRecoveryMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		//nolint:nonamedreturns // named err lets the deferred recover replace the returned error
		return func(c *echo.Context) (err error) {
			defer func() {
				if recovered := recover(); recovered != nil {
					if abort, ok := recovered.(error); ok && errors.Is(abort, http.ErrAbortHandler) {
						panic(abort)
					}
					slog.ErrorContext(c.Request().Context(), "panic recovered", slog.Any("error", recovered))
					err = Error(c, ErrorCode500)
				}
			}()

			return next(c)
		}
	}
}

func NewSessionMiddleware(sessions usecases.SessionUsecase) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			cookie, err := c.Cookie(AuthCookieName)
			if err != nil {
				return next(c)
			}

			r := c.Request()
			session, err := sessions.Continue(r.Context(), cookie.Value)
			if errors.Is(err, usecases.ErrSessionInvalid) {
				c.SetCookie(NewAuthCookie("", -1))
				return next(c)
			}
			if err != nil {
				slog.ErrorContext(r.Context(), "continue session", slog.Any("error", err))
				return Error(c, ErrorCode500)
			}

			c.SetCookie(NewAuthCookie(cookie.Value, 86400))

			roles := make([]string, len(session.Roles))
			for i, role := range session.Roles {
				roles[i] = string(role)
			}
			ctx := SetUserIntoContext(r.Context(), User{
				ID:    session.UserID,
				Name:  session.UserName,
				Roles: roles,
			})
			c.SetRequest(r.WithContext(ctx))
			return next(c)
		}
	}
}

func NewSigninRequiredMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if IsAuthorized(c.Request().Context()) {
				return next(c)
			}
			return redirect(c, "/account/signin")
		}
	}
}

func NewPrivilegedRequiredMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if IsPrivileged(c.Request().Context()) {
				return next(c)
			}
			return redirect(c, "/")
		}
	}
}

func NewByteLimitMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			r := c.Request()
			r.Body = http.MaxBytesReader(c.Response(), r.Body, 1<<20)
			if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
				if err := r.ParseForm(); err != nil {
					if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
						http.Error(c.Response(), "request body too large", http.StatusRequestEntityTooLarge)
						return nil
					}
					http.Error(c.Response(), "bad request", http.StatusBadRequest)
					return nil
				}
			}
			return next(c)
		}
	}
}

func NewCrossOriginProtectionMiddleware() echo.MiddlewareFunc {
	protection := http.NewCrossOriginProtection()
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if err := protection.Check(c.Request()); err != nil {
				http.Error(c.Response(), err.Error(), http.StatusForbidden)
				return nil
			}
			return next(c)
		}
	}
}
