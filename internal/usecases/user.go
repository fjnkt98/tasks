package usecases

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fjnkt98/tasks/internal/domain"
)

type UserList struct {
	Users   []domain.User
	HasNext bool
}

type UserDetail struct {
	User       domain.User
	TaskCount  int
	DoneCount  int
	Roles      []domain.Role
	Activities []domain.Activity
}

type UserUsecase interface {
	List(ctx context.Context, page int, limit int) (*UserList, error)
	Get(ctx context.Context, id int) (*UserDetail, error)
	GrantRole(ctx context.Context, id int, role string) error
	RevokeRole(ctx context.Context, id int, role string) error
}

type userUsecase struct {
	db         *sql.DB
	activities ActivityRepository
	tasks      TaskRepository
	users      UserRepository
}

func NewUserUsecase(db *sql.DB, users UserRepository, tasks TaskRepository, activities ActivityRepository) *userUsecase {
	return &userUsecase{
		db:         db,
		users:      users,
		tasks:      tasks,
		activities: activities,
	}
}

var _ UserUsecase = &userUsecase{}

func (u *userUsecase) List(ctx context.Context, page int, limit int) (*UserList, error) {
	offset := (page - 1) * limit
	users, err := u.users.List(ctx, u.db, limit+1, offset)
	if err != nil {
		return nil, fmt.Errorf("%w: list users: %w", ErrInternal, err)
	}

	hasNext := len(users) == limit+1
	if hasNext {
		users = users[:limit]
	}

	return &UserList{
		Users:   users,
		HasNext: hasNext,
	}, nil
}

func (u *userUsecase) Get(ctx context.Context, id int) (*UserDetail, error) {
	user, err := u.users.FindByID(ctx, u.db, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("%w: find user: %w", ErrInternal, err)
	}

	taskCount, err := u.tasks.Count(ctx, u.db, user.ID())
	if err != nil {
		return nil, fmt.Errorf("%w: count tasks: %w", ErrInternal, err)
	}

	doneCount, err := u.tasks.CountByStatus(ctx, u.db, user.ID(), domain.TaskStatusDone)
	if err != nil {
		return nil, fmt.Errorf("%w: count done tasks: %w", ErrInternal, err)
	}

	activities, err := u.activities.ListByUserID(ctx, u.db, user.ID())
	if err != nil {
		return nil, fmt.Errorf("%w: list activities: %w", ErrInternal, err)
	}

	return &UserDetail{
		User:       user,
		TaskCount:  taskCount,
		DoneCount:  doneCount,
		Roles:      user.Roles(),
		Activities: activities,
	}, nil
}

func (u *userUsecase) GrantRole(ctx context.Context, userID int, role string) error {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	user, err := u.users.FindByID(ctx, tx, userID)
	if err != nil {
		return fmt.Errorf("%w: find user: %w", ErrInternal, err)
	}

	if err := user.GrantRole(domain.Role(role)); err != nil {
		return err
	}
	if err := u.users.Save(ctx, tx, user); err != nil {
		return fmt.Errorf("%w: save user: %w", ErrInternal, err)
	}
	if err := saveEvents(ctx, tx, u.activities, user.Activities()); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return nil
}

func (u *userUsecase) RevokeRole(ctx context.Context, userID int, role string) error {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	user, err := u.users.FindByID(ctx, tx, userID)
	if err != nil {
		return fmt.Errorf("%w: find user: %w", ErrInternal, err)
	}

	if err := user.RevokeRole(domain.Role(role)); err != nil {
		return err
	}
	if err := u.users.Save(ctx, tx, user); err != nil {
		return fmt.Errorf("%w: save user: %w", ErrInternal, err)
	}
	if err := saveEvents(ctx, tx, u.activities, user.Activities()); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return nil
}
