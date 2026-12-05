package usecases

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/fjnkt98/tasks/internal/domain"
)

var ErrUserAlreadyExists = errors.New("user already exists")

func NewSessionToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

type AccountUsecase interface {
	Signup(ctx context.Context, username, password string) error
	Signin(ctx context.Context, username, password string) (string, error)
	ChangePassword(ctx context.Context, userID int, password string, newPassword string) error
	Signout(ctx context.Context, token string) error
	Delete(ctx context.Context, userID int, password string) error
}

type accountUsecase struct {
	db         *sql.DB
	users      UserRepository
	sessions   SessionRepository
	roles      RoleRepository
	activities ActivityRepository
}

var _ AccountUsecase = &accountUsecase{}

func NewAccountUsecase(db *sql.DB, users UserRepository, sessions SessionRepository, roles RoleRepository, activities ActivityRepository) *accountUsecase {
	return &accountUsecase{
		db:         db,
		users:      users,
		sessions:   sessions,
		roles:      roles,
		activities: activities,
	}
}

func (u *accountUsecase) Signup(ctx context.Context, username string, password string) error {
	pw, err := domain.NewPassword(password)
	if err != nil {
		return err
	}

	digest, err := bcrypt.GenerateFromPassword([]byte(pw.String()), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("%w: generate digest: %w", ErrInternal, err)
	}

	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	user, err := domain.NewUser(0, username, string(digest))
	if err != nil {
		return err
	}
	if _, err = u.users.New(ctx, tx, user); err != nil {
		if errors.Is(err, ErrUniqueConstraint) {
			return ErrUserAlreadyExists
		}
		return fmt.Errorf("%w: new user: %w", ErrInternal, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return nil
}

func (u *accountUsecase) Signin(ctx context.Context, username string, password string) (string, error) {
	pw, err := domain.NewPassword(password)
	if err != nil {
		return "", err
	}

	user, err := u.users.FindByName(ctx, u.db, username)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("%w: find user by name: %w", ErrInternal, err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Digest()), []byte(pw.String())); err != nil {
		return "", ErrInvalidCredentials
	}

	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	session, err := domain.NewSession(&user, NewSessionToken(), time.Now().Add(24*time.Hour))
	if err != nil {
		return "", err
	}
	if err := session.RecordSignIn(); err != nil {
		return "", err
	}
	if err := u.sessions.New(ctx, tx, session); err != nil {
		return "", fmt.Errorf("%w: new session: %w", ErrInternal, err)
	}
	if err := saveEvents(ctx, tx, u.activities, session.Activities()); err != nil {
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return session.Token(), nil
}

func (u *accountUsecase) ChangePassword(ctx context.Context, userID int, password string, newPassword string) error {
	current, err := domain.NewPassword(password)
	if err != nil {
		return err
	}
	next, err := domain.NewPassword(newPassword)
	if err != nil {
		return err
	}

	user, err := u.users.FindByID(ctx, u.db, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidCredentials
		}
		return fmt.Errorf("%w: find user by id: %w", ErrInternal, err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Digest()), []byte(current.String())); err != nil {
		return ErrInvalidCredentials
	}

	digest, err := bcrypt.GenerateFromPassword([]byte(next.String()), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("%w: generate digest for new password: %w", ErrInternal, err)
	}

	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	user, err = u.users.FindByID(ctx, tx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidCredentials
		}
		return fmt.Errorf("%w: find user by id: %w", ErrInternal, err)
	}

	if err := user.ChangePassword(string(digest)); err != nil {
		return err
	}
	if err := u.users.Save(ctx, tx, user); err != nil {
		return fmt.Errorf("%w: save user: %w", ErrInternal, err)
	}

	if _, err := u.sessions.DeleteByUserID(ctx, tx, userID); err != nil {
		return fmt.Errorf("%w: delete session by user id: %w", ErrInternal, err)
	}
	if err := saveEvents(ctx, tx, u.activities, user.Activities()); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return nil
}

func (u *accountUsecase) Signout(ctx context.Context, token string) error {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	session, err := u.sessions.FindByToken(ctx, tx, token)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return fmt.Errorf("%w: find session by token: %w", ErrInternal, err)
	}

	ok, err := u.sessions.DeleteByToken(ctx, tx, token)
	if err != nil {
		return fmt.Errorf("%w: delete session by token: %w", ErrInternal, err)
	}

	if ok {
		if err := session.RecordSignOut(); err != nil {
			return err
		}
		if err := saveEvents(ctx, tx, u.activities, session.Activities()); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return nil
}

func (u *accountUsecase) Delete(ctx context.Context, userID int, password string) error {
	pw, err := domain.NewPassword(password)
	if err != nil {
		return err
	}

	user, err := u.users.FindByID(ctx, u.db, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidCredentials
		}
		return fmt.Errorf("%w: find user: %w", ErrInternal, err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Digest()), []byte(pw.String())); err != nil {
		return ErrInvalidCredentials
	}

	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	ok, err := u.users.Delete(ctx, tx, userID)
	if err != nil {
		return fmt.Errorf("%w: delete user: %w", ErrInternal, err)
	}
	if !ok {
		return ErrInvalidCredentials
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return nil
}
