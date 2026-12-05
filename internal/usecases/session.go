package usecases

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/fjnkt98/tasks/internal/domain"
)

type CurrentSession struct {
	UserID   int
	UserName string
	Roles    []domain.Role
}

var ErrSessionInvalid = errors.New("session invalid")

type SessionUsecase interface {
	Continue(ctx context.Context, token string) (*CurrentSession, error)
}

type sessionUsecase struct {
	db       *sql.DB
	sessions SessionRepository
}

var _ SessionUsecase = &sessionUsecase{}

func NewSessionUsecase(db *sql.DB, sessions SessionRepository) *sessionUsecase {
	return &sessionUsecase{
		db:       db,
		sessions: sessions,
	}
}

func (u *sessionUsecase) Continue(ctx context.Context, token string) (*CurrentSession, error) {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: begin transaction: %w", ErrInternal, err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback errors after Commit are expected

	session, err := u.sessions.FindByToken(ctx, tx, token)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrSessionInvalid
		}
		return nil, fmt.Errorf("%w: find session by token: %w", ErrInternal, err)
	}

	now := time.Now()
	if session.Expired(now) {
		if _, err := u.sessions.DeleteByToken(ctx, tx, session.Token()); err != nil {
			return nil, fmt.Errorf("%w: delete session by token: %w", ErrInternal, err)
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
		}
		return nil, ErrSessionInvalid
	}

	user := session.User()
	if user == nil {
		return nil, fmt.Errorf("%w: session user is missing", ErrInternal)
	}

	session.SetExpiresAt(now.Add(24 * time.Hour))
	if err := u.sessions.Save(ctx, tx, session); err != nil {
		return nil, fmt.Errorf("%w: save session: %w", ErrInternal, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("%w: commit transaction: %w", ErrInternal, err)
	}

	return &CurrentSession{
		UserID:   user.ID(),
		UserName: user.Name(),
		Roles:    user.Roles(),
	}, nil
}
