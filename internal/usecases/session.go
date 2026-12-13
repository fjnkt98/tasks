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

type continueTxResult struct {
	current *CurrentSession
	invalid bool
}

func (u *sessionUsecase) Continue(ctx context.Context, token string) (*CurrentSession, error) {
	result, err := withTx(ctx, u.db, func(tx *sql.Tx) (continueTxResult, error) {
		session, err := u.sessions.FindByToken(ctx, tx, token)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return continueTxResult{current: nil, invalid: true}, nil
			}
			return continueTxResult{}, fmt.Errorf("find session by token: %w", err)
		}

		now := time.Now()
		if session.Expired(now) {
			if _, err := u.sessions.DeleteByToken(ctx, tx, session.Token()); err != nil {
				return continueTxResult{}, fmt.Errorf("delete session by token: %w", err)
			}
			return continueTxResult{current: nil, invalid: true}, nil
		}

		user := session.User()
		if user == nil {
			return continueTxResult{}, domain.ErrSessionUserRequired
		}

		session.SetExpiresAt(now.Add(24 * time.Hour))
		if err := u.sessions.Save(ctx, tx, session); err != nil {
			return continueTxResult{}, fmt.Errorf("save session: %w", err)
		}

		return continueTxResult{
			current: &CurrentSession{
				UserID:   user.ID(),
				UserName: user.Name(),
				Roles:    user.Roles(),
			},
			invalid: false,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	if result.invalid {
		return nil, ErrSessionInvalid
	}
	return result.current, nil
}
