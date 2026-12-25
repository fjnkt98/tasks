package controllers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"

	"github.com/fjnkt98/tasks/internal/domain"
	"github.com/fjnkt98/tasks/internal/usecases"
)

type UserHandler struct {
	users usecases.UserUsecase
}

func NewUserHandler(users usecases.UserUsecase) *UserHandler {
	return &UserHandler{
		users: users,
	}
}

func (h *UserHandler) Index(c *echo.Context) error {
	r := c.Request()
	values := r.URL.Query()
	var err error

	page := 1
	if p := values.Get("page"); p != "" {
		page, err = strconv.Atoi(p)
		if err != nil {
			page = 1
		}
		page = max(page, 1)
	}
	if page > 1000 {
		return Error(c, ErrorCode400)
	}

	users, err := h.users.List(r.Context(), page, 100)
	if err != nil {
		slog.ErrorContext(r.Context(), "select users", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	data := struct {
		LayoutData
		Users   []domain.User
		Prev    int
		Current int
		Next    int
		HasPrev bool
		HasNext bool
	}{
		LayoutData: LayoutData{
			Authorized:  IsAuthorized(r.Context()),
			AccountName: GetUserFromContext(r.Context()).Name,
		},
		Users:   users.Users,
		Prev:    max(page-1, 1),
		Current: page,
		Next:    page + 1,
		HasPrev: page-1 > 0,
		HasNext: users.HasNext && page < 1000,
	}

	if IsHTMX(r) {
		return render(c, http.StatusOK, "partial/users", &data)
	}
	return render(c, http.StatusOK, "page/users", &data)
}

func (h *UserHandler) Show(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return Error(c, ErrorCode404)
	}

	ctx := c.Request().Context()
	detail, err := h.users.Get(ctx, id)
	if err != nil {
		if errors.Is(err, usecases.ErrNotFound) {
			return Error(c, ErrorCode404)
		}
		slog.ErrorContext(ctx, "get user", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	roles := make([]string, len(detail.Roles))
	for i, role := range detail.Roles {
		roles[i] = string(role)
	}

	data := struct {
		LayoutData
		UserID     int
		UserName   string
		Roles      []string
		TaskCount  int
		DoneCount  int
		Activities []domain.Activity
	}{
		LayoutData: LayoutData{
			Authorized:  IsAuthorized(ctx),
			AccountName: GetUserFromContext(ctx).Name,
		},
		UserID:     detail.User.ID(),
		UserName:   detail.User.Name(),
		Roles:      roles,
		TaskCount:  detail.TaskCount,
		DoneCount:  detail.DoneCount,
		Activities: detail.Activities,
	}

	return render(c, http.StatusOK, "page/user", data)
}
