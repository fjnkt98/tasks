package controllers

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/fjnkt98/tasks/internal/domain"
	"github.com/fjnkt98/tasks/internal/usecases"
)

type TaskData struct {
	LayoutData
	Tasks     []domain.Task
	LastIndex int
	NextPage  int
	Limit     int
	Status    string
}

type TaskHandler struct {
	tasks usecases.TaskUsecase
}

func NewTaskHandler(tasks usecases.TaskUsecase) *TaskHandler {
	return &TaskHandler{
		tasks: tasks,
	}
}

func (h *TaskHandler) Index(c *echo.Context) error {
	r := c.Request()
	user := GetUserFromContext(r.Context())

	values := r.URL.Query()
	var err error

	page := 1
	if p := values.Get("page"); p != "" {
		page, err = strconv.Atoi(p)
		if err != nil {
			page = 1
		}
		page = min(1000, max(1, page))
	}

	limit := 10
	if l := values.Get("limit"); l != "" {
		limit, err = strconv.Atoi(l)
		if err != nil {
			limit = 10
		}
		limit = min(1000, max(1, limit))
	}

	status := values.Get("status")
	if status != "" {
		if _, err := domain.ParseTaskStatus(status); err != nil {
			status = ""
		}
	}

	tasks, err := h.tasks.List(r.Context(), user.ID, status, limit, page)
	if err != nil {
		slog.ErrorContext(r.Context(), "list tasks", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	data := TaskData{
		LayoutData: LayoutData{
			Authorized:  IsAuthorized(r.Context()),
			AccountName: GetUserFromContext(r.Context()).Name,
		},
		Tasks:     tasks,
		LastIndex: len(tasks) - 1,
		NextPage:  page + 1,
		Limit:     limit,
		Status:    status,
	}
	if page >= 1000 {
		data.LastIndex = -1
	}

	if IsHTMX(r) {
		return render(c, http.StatusOK, "partial/tasks", &data)
	}
	return render(c, http.StatusOK, "page/tasks", &data)
}

func (h *TaskHandler) Show(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return Error(c, ErrorCode404)
	}

	ctx := c.Request().Context()
	user := GetUserFromContext(ctx)

	task, err := h.tasks.Get(ctx, user.ID, id)
	if err != nil {
		slog.ErrorContext(ctx, "get task", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	return render(c, http.StatusOK, "partial/tasks", &TaskData{
		LayoutData: LayoutData{
			Authorized:  IsAuthorized(ctx),
			AccountName: user.Name,
		},
		Tasks:     []domain.Task{task},
		LastIndex: -1,
		NextPage:  0,
		Limit:     0,
		Status:    "",
	})
}

func (h *TaskHandler) Edit(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return Error(c, ErrorCode404)
	}

	ctx := c.Request().Context()
	user := GetUserFromContext(ctx)

	task, err := h.tasks.Get(ctx, user.ID, id)
	if err != nil {
		slog.ErrorContext(ctx, "get task", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	return render(c, http.StatusOK, "partial/task_edit", task)
}

func (h *TaskHandler) Create(c *echo.Context) error {
	r := c.Request()
	title := strings.TrimSpace(r.PostForm.Get("title"))
	if title == "" {
		return Error(c, ErrorCode400)
	}

	user := GetUserFromContext(r.Context())

	task, err := h.tasks.Add(r.Context(), user.ID, title)
	if err != nil {
		return MapUsecaseError(c, err, "add task")
	}

	return render(c, http.StatusCreated, "partial/tasks", &TaskData{
		LayoutData: LayoutData{Authorized: false, AccountName: ""},
		Tasks:      []domain.Task{task},
		LastIndex:  -1,
		NextPage:   0,
		Limit:      0,
		Status:     "",
	})
}

func (h *TaskHandler) UpdateTitle(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return Error(c, ErrorCode404)
	}

	r := c.Request()
	title := strings.TrimSpace(r.PostForm.Get("title"))
	if title == "" {
		return Error(c, ErrorCode400)
	}

	user := GetUserFromContext(r.Context())

	task, err := h.tasks.UpdateTitle(r.Context(), user.ID, id, title)
	if err != nil {
		return MapUsecaseError(c, err, "update task title")
	}

	return render(c, http.StatusOK, "partial/tasks", &TaskData{
		LayoutData: LayoutData{Authorized: false, AccountName: ""},
		Tasks:      []domain.Task{task},
		LastIndex:  -1,
		NextPage:   0,
		Limit:      0,
		Status:     "",
	})
}

func (h *TaskHandler) UpdateStatus(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return Error(c, ErrorCode404)
	}

	r := c.Request()
	status := r.PostForm.Get("status")
	if _, err := domain.ParseTaskStatus(status); err != nil {
		return Error(c, ErrorCode400)
	}

	user := GetUserFromContext(r.Context())

	if _, err := h.tasks.UpdateStatus(r.Context(), user.ID, id, status); err != nil {
		return MapUsecaseError(c, err, "update task status")
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *TaskHandler) Destroy(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return Error(c, ErrorCode404)
	}

	ctx := c.Request().Context()
	user := GetUserFromContext(ctx)

	if err := h.tasks.Delete(ctx, user.ID, id); err != nil {
		slog.ErrorContext(ctx, "delete task", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	return c.NoContent(http.StatusOK)
}
