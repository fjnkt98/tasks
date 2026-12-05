package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fjnkt98/tasks/internal/domain"
	"github.com/fjnkt98/tasks/internal/usecases"
)

type taskRepository struct {
	users *userRepository
}

func NewTaskRepository() *taskRepository {
	return &taskRepository{
		users: NewUserRepository(),
	}
}

var _ usecases.TaskRepository = &taskRepository{}

func (r *taskRepository) buildTask(id int, user *domain.User, title, status string) (domain.Task, error) {
	st, err := domain.ParseTaskStatus(status)
	if err != nil {
		return domain.Task{}, err
	}
	return domain.NewTask(id, user, title, st)
}

func (r *taskRepository) New(ctx context.Context, db usecases.DBTX, task domain.Task) (domain.Task, error) {
	user := task.User()
	if user == nil {
		return domain.Task{}, fmt.Errorf("%w: task user is required", domain.ErrTaskUserRequired)
	}
	if !task.IsNew() {
		return domain.Task{}, fmt.Errorf("%w: new requires an unsaved task", usecases.ErrInvalidArgument)
	}

	q := "INSERT INTO tasks (user_id, title, status) VALUES (?, ?, ?) RETURNING id, title, status"
	row := db.QueryRowContext(ctx, q, user.ID(), task.Title(), string(task.Status()))
	var id int
	var title, status string
	if err := row.Scan(&id, &title, &status); err != nil {
		return domain.Task{}, fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	return r.buildTask(id, user, title, status)
}

func (r *taskRepository) Save(ctx context.Context, db usecases.DBTX, task domain.Task) error {
	user := task.User()
	if user == nil {
		return fmt.Errorf("%w: task user is required", domain.ErrTaskUserRequired)
	}
	if task.IsNew() {
		return fmt.Errorf("%w: save requires a persisted task", usecases.ErrInvalidArgument)
	}

	q := "UPDATE tasks SET title = ?, status = ?, updated_at = UNIXEPOCH() WHERE user_id = ? AND id = ?"
	result, err := db.ExecContext(ctx, q, task.Title(), string(task.Status()), user.ID(), task.ID())
	if err != nil {
		return fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: rows affected: %w", usecases.ErrInternal, err)
	}
	if count == 0 {
		return usecases.ErrNotFound
	}
	return nil
}

func (r *taskRepository) FindByID(ctx context.Context, db usecases.DBTX, userID int, id int) (domain.Task, error) {
	user, err := r.users.FindByID(ctx, db, userID)
	if err != nil {
		return domain.Task{}, err
	}

	q := "SELECT id, title, status FROM tasks WHERE user_id = ? AND id = ?"
	row := db.QueryRowContext(ctx, q, userID, id)
	var taskID int
	var title, status string
	if err := row.Scan(&taskID, &title, &status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Task{}, usecases.ErrNotFound
		}
		return domain.Task{}, fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	return r.buildTask(taskID, &user, title, status)
}

func (r *taskRepository) List(ctx context.Context, db usecases.DBTX, userID int, limit int, offset int) ([]domain.Task, error) {
	user, err := r.users.FindByID(ctx, db, userID)
	if err != nil {
		return nil, err
	}
	owner := &user

	q := "SELECT id, title, status FROM tasks WHERE user_id = ? ORDER BY status ASC, id DESC LIMIT ? OFFSET ?"
	rows, err := db.QueryContext(ctx, q, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		var id int
		var title, status string
		if err := rows.Scan(&id, &title, &status); err != nil {
			return nil, fmt.Errorf("%w: scan rows: %w", usecases.ErrInternal, err)
		}
		task, err := r.buildTask(id, owner, title, status)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: rows: %w", usecases.ErrInternal, err)
	}
	return tasks, nil
}

func (r *taskRepository) ListByStatus(ctx context.Context, db usecases.DBTX, userID int, status domain.TaskStatus, limit int, offset int) ([]domain.Task, error) {
	user, err := r.users.FindByID(ctx, db, userID)
	if err != nil {
		return nil, err
	}
	owner := &user

	q := "SELECT id, title, status FROM tasks WHERE user_id = ? AND status = ? ORDER BY status ASC, id DESC LIMIT ? OFFSET ?"
	rows, err := db.QueryContext(ctx, q, userID, string(status), limit, offset)
	if err != nil {
		return nil, fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		var id int
		var title, st string
		if err := rows.Scan(&id, &title, &st); err != nil {
			return nil, fmt.Errorf("%w: scan rows: %w", usecases.ErrInternal, err)
		}
		task, err := r.buildTask(id, owner, title, st)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: rows: %w", usecases.ErrInternal, err)
	}
	return tasks, nil
}

func (r *taskRepository) Delete(ctx context.Context, db usecases.DBTX, userID int, id int) (bool, error) {
	q := "DELETE FROM tasks WHERE user_id = ? AND id = ?"
	result, err := db.ExecContext(ctx, q, userID, id)
	if err != nil {
		return false, fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("%w: rows affected: %w", usecases.ErrInternal, err)
	}
	return count > 0, nil
}

func (r *taskRepository) Count(ctx context.Context, db usecases.DBTX, userID int) (int, error) {
	q := "SELECT COUNT(*) FROM tasks WHERE user_id = ?"
	row := db.QueryRowContext(ctx, q, userID)
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	return count, nil
}

func (r *taskRepository) CountByStatus(ctx context.Context, db usecases.DBTX, userID int, status domain.TaskStatus) (int, error) {
	q := "SELECT COUNT(*) FROM tasks WHERE user_id = ? AND status = ?"
	row := db.QueryRowContext(ctx, q, userID, string(status))
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	return count, nil
}
