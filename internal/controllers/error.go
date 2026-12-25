package controllers

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/fjnkt98/tasks/internal/domain"
	"github.com/fjnkt98/tasks/internal/views"
)

type ErrorCode int

const (
	ErrorCode400 ErrorCode = iota
	ErrorCode404
	ErrorCode500
)

var mapping = map[ErrorCode]struct {
	message  string
	template string
	status   int
}{
	ErrorCode400: {
		message:  "bad request",
		template: "page/400",
		status:   http.StatusBadRequest,
	},
	ErrorCode404: {
		message:  "not found",
		template: "page/404",
		status:   http.StatusNotFound,
	},
	ErrorCode500: {
		message:  "server error",
		template: "page/500",
		status:   http.StatusInternalServerError,
	},
}

func MapUsecaseError(c *echo.Context, err error, logMsg string) error {
	if errors.Is(err, domain.ErrValidation) {
		return Error(c, ErrorCode400)
	}
	slog.ErrorContext(c.Request().Context(), logMsg, slog.Any("error", err))
	return Error(c, ErrorCode500)
}

func Error(c *echo.Context, code ErrorCode) error {
	metadata, ok := mapping[code]
	if !ok {
		panic(fmt.Sprintf("unknown error code %d", code))
	}

	r := c.Request()
	if IsHTMX(r) {
		http.Error(c.Response(), metadata.message, metadata.status)
		return nil
	}

	data := LayoutData{
		Authorized:  IsAuthorized(r.Context()),
		AccountName: GetUserFromContext(r.Context()).Name,
	}

	body, err := views.Render(metadata.template, &data)
	if err != nil {
		slog.ErrorContext(r.Context(), "render template", slog.Any("error", err))
		http.Error(c.Response(), "server error", http.StatusInternalServerError)
		return nil
	}

	return c.Blob(metadata.status, "text/html; charset=utf-8", body)
}
