package usecases

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/fjnkt98/tasks/internal/domain"
)

type AdminUsecase interface {
	Setup(ctx context.Context, username, password string) error
}

type adminUsecase struct {
	db       *sql.DB
	accounts UserRepository
	sessions SessionRepository
	roles    RoleRepository
}

func NewAdminUsecase(db *sql.DB, accounts UserRepository, sessions SessionRepository, roles RoleRepository) *adminUsecase {
	return &adminUsecase{
		db:       db,
		accounts: accounts,
		sessions: sessions,
		roles:    roles,
	}
}

var _ AdminUsecase = &adminUsecase{}

func (u *adminUsecase) Setup(ctx context.Context, username, password string) error {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	role, err := u.roles.Ensure(ctx, tx, domain.RoleAdmin)
	if err != nil {
		return fmt.Errorf("%w: ensure admin role: %w", ErrInternal, err)
	}

	pw, err := domain.NewPassword(password)
	if err != nil {
		return err
	}

	digest, err := bcrypt.GenerateFromPassword([]byte(pw.String()), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("%w: generate digest for admin password: %w", ErrInternal, err)
	}

	admin, err := u.accounts.FindByName(ctx, tx, username)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: find admin: %w", ErrInternal, err)
		}
		admin, err = domain.NewUser(0, username, string(digest))
		if err != nil {
			return err
		}
	} else {
		if err := admin.ChangePassword(string(digest)); err != nil {
			return err
		}
	}

	if err := admin.GrantRole(role); err != nil {
		return err
	}
	if admin.IsNew() {
		admin, err = u.accounts.New(ctx, tx, admin)
		if err != nil {
			return fmt.Errorf("%w: new admin: %w", ErrInternal, err)
		}
	} else {
		if err := u.accounts.Save(ctx, tx, admin); err != nil {
			return fmt.Errorf("%w: save admin: %w", ErrInternal, err)
		}
	}

	users, err := u.accounts.ListByRole(ctx, tx, role)
	if err != nil {
		return fmt.Errorf("%w: list users which have admin role: %w", ErrInternal, err)
	}
	for _, user := range users {
		if user.ID() == admin.ID() {
			continue
		}
		if _, err := u.accounts.Delete(ctx, tx, user.ID()); err != nil {
			return fmt.Errorf("%w: delete old admin user: %w", ErrInternal, err)
		}
	}

	if _, err := u.sessions.DeleteByUserID(ctx, tx, admin.ID()); err != nil {
		return fmt.Errorf("%w: delete admin's sessions: %w", ErrInternal, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return nil
}
