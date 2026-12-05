package usecases

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fjnkt98/tasks/internal/domain"
)

type TaskUsecase interface {
	List(ctx context.Context, userID int, status string, limit int, page int) ([]domain.Task, error)
	Get(ctx context.Context, userID int, id int) (domain.Task, error)
	Add(ctx context.Context, userID int, title string) (domain.Task, error)
	UpdateTitle(ctx context.Context, userID int, id int, title string) (domain.Task, error)
	UpdateStatus(ctx context.Context, userID int, id int, status string) (domain.Task, error)
	Delete(ctx context.Context, userID int, id int) error
	Count(ctx context.Context, userID int, status string) (int, error)
}

type taskUsecase struct {
	db         *sql.DB
	tasks      TaskRepository
	users      UserRepository
	activities ActivityRepository
}

func NewTaskUsecase(db *sql.DB, tasks TaskRepository, users UserRepository, activities ActivityRepository) *taskUsecase {
	return &taskUsecase{
		db:         db,
		tasks:      tasks,
		users:      users,
		activities: activities,
	}
}

var _ TaskUsecase = &taskUsecase{}

func (u *taskUsecase) List(ctx context.Context, userID int, status string, limit int, page int) ([]domain.Task, error) {
	offset := limit * (page - 1)

	if status == "" {
		tasks, err := u.tasks.List(ctx, u.db, userID, limit, offset)
		if err != nil {
			return nil, fmt.Errorf("%w: list tasks: %w", ErrInternal, err)
		}
		return tasks, nil
	}

	st, err := domain.ParseTaskStatus(status)
	if err != nil {
		return nil, err
	}
	tasks, err := u.tasks.ListByStatus(ctx, u.db, userID, st, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("%w: list tasks by status: %w", ErrInternal, err)
	}
	return tasks, nil
}

func (u *taskUsecase) Get(ctx context.Context, userID int, id int) (domain.Task, error) {
	task, err := u.tasks.FindByID(ctx, u.db, userID, id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("%w: get task by id: %w", ErrInternal, err)
	}
	return task, nil
}

func (u *taskUsecase) Add(ctx context.Context, userID int, title string) (domain.Task, error) {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Task{}, fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	user, err := u.users.FindByID(ctx, tx, userID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("%w: find user: %w", ErrInternal, err)
	}

	task, err := domain.NewTask(0, &user, title, domain.TaskStatusCreated)
	if err != nil {
		return domain.Task{}, err
	}
	task, err = u.tasks.New(ctx, tx, task)
	if err != nil {
		return domain.Task{}, fmt.Errorf("%w: new task: %w", ErrInternal, err)
	}
	if err := task.RecordAdded(); err != nil {
		return domain.Task{}, err
	}
	if err := saveEvents(ctx, tx, u.activities, task.Activities()); err != nil {
		return domain.Task{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Task{}, fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return task, nil
}

func (u *taskUsecase) UpdateTitle(ctx context.Context, userID int, id int, title string) (domain.Task, error) {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Task{}, fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	task, err := u.tasks.FindByID(ctx, tx, userID, id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("%w: find task: %w", ErrInternal, err)
	}

	if err := task.ChangeTitle(title); err != nil {
		return domain.Task{}, err
	}
	if err := u.tasks.Save(ctx, tx, task); err != nil {
		return domain.Task{}, fmt.Errorf("%w: save task: %w", ErrInternal, err)
	}
	if err := saveEvents(ctx, tx, u.activities, task.Activities()); err != nil {
		return domain.Task{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Task{}, fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return task, nil
}

func (u *taskUsecase) UpdateStatus(ctx context.Context, userID int, id int, status string) (domain.Task, error) {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Task{}, fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	task, err := u.tasks.FindByID(ctx, tx, userID, id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("%w: find task: %w", ErrInternal, err)
	}

	if err := task.ChangeStatus(status); err != nil {
		return domain.Task{}, err
	}
	if err := u.tasks.Save(ctx, tx, task); err != nil {
		return domain.Task{}, fmt.Errorf("%w: save task: %w", ErrInternal, err)
	}
	if err := saveEvents(ctx, tx, u.activities, task.Activities()); err != nil {
		return domain.Task{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Task{}, fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return task, nil
}

func (u *taskUsecase) Delete(ctx context.Context, userID int, id int) error {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	task, err := u.tasks.FindByID(ctx, tx, userID, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			if err := tx.Commit(); err != nil {
				return fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
			}
			return nil
		}
		return fmt.Errorf("%w: find task: %w", ErrInternal, err)
	}

	if err := task.RecordDeleted(); err != nil {
		return err
	}

	ok, err := u.tasks.Delete(ctx, tx, userID, id)
	if err != nil {
		return fmt.Errorf("%w: delete task: %w", ErrInternal, err)
	}
	if !ok {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
		}
		return nil
	}

	if err := saveEvents(ctx, tx, u.activities, task.Activities()); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return nil
}

func (u *taskUsecase) Count(ctx context.Context, userID int, status string) (int, error) {
	if status == "" {
		count, err := u.tasks.Count(ctx, u.db, userID)
		if err != nil {
			return 0, fmt.Errorf("%w: count tasks: %w", ErrInternal, err)
		}
		return count, nil
	}

	st, err := domain.ParseTaskStatus(status)
	if err != nil {
		return 0, err
	}
	count, err := u.tasks.CountByStatus(ctx, u.db, userID, st)
	if err != nil {
		return 0, fmt.Errorf("%w: count tasks: %w", ErrInternal, err)
	}
	return count, nil
}
