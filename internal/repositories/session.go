package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/fjnkt98/tasks/internal/domain"
	"github.com/fjnkt98/tasks/internal/usecases"
)

type sessionRepository struct {
	users *userRepository
}

func NewSessionRepository() *sessionRepository {
	return &sessionRepository{
		users: NewUserRepository(),
	}
}

var _ usecases.SessionRepository = &sessionRepository{}

func (r *sessionRepository) New(ctx context.Context, db usecases.DBTX, session domain.Session) error {
	user := session.User()
	if user == nil {
		return fmt.Errorf("%w: session user is required", domain.ErrSessionUserRequired)
	}

	q := "INSERT INTO sessions (user_id, token, expires_at) VALUES (?, ?, ?)"
	if _, err := db.ExecContext(ctx, q, user.ID(), session.Token(), session.ExpiresAt().Unix()); err != nil {
		return fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	return nil
}

func (r *sessionRepository) Save(ctx context.Context, db usecases.DBTX, session domain.Session) error {
	user := session.User()
	if user == nil {
		return fmt.Errorf("%w: session user is required", domain.ErrSessionUserRequired)
	}

	q := "UPDATE sessions SET expires_at = ? WHERE token = ?"
	result, err := db.ExecContext(ctx, q, session.ExpiresAt().Unix(), session.Token())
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

func (r *sessionRepository) FindByToken(ctx context.Context, db usecases.DBTX, token string) (domain.Session, error) {
	q := "SELECT user_id, token, expires_at FROM sessions WHERE token = ?"
	row := db.QueryRowContext(ctx, q, token)
	var owner int
	var sessionToken string
	var expiresUnix int64
	if err := row.Scan(&owner, &sessionToken, &expiresUnix); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Session{}, usecases.ErrNotFound
		}
		return domain.Session{}, fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}

	user, err := r.users.FindByID(ctx, db, owner)
	if err != nil {
		return domain.Session{}, err
	}
	return domain.NewSession(&user, sessionToken, time.Unix(expiresUnix, 0).UTC())
}

func (r *sessionRepository) DeleteByToken(ctx context.Context, db usecases.DBTX, token string) (bool, error) {
	q := "DELETE FROM sessions WHERE token = ?"
	result, err := db.ExecContext(ctx, q, token)
	if err != nil {
		return false, fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("%w: rows affected", usecases.ErrInternal)
	}
	return count > 0, nil
}

func (r *sessionRepository) DeleteByUserID(ctx context.Context, db usecases.DBTX, userID int) (bool, error) {
	q := "DELETE FROM sessions WHERE user_id = ?"
	result, err := db.ExecContext(ctx, q, userID)
	if err != nil {
		return false, fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("%w: rows affected", usecases.ErrInternal)
	}
	return count > 0, nil
}

func (r *sessionRepository) DeleteExpired(ctx context.Context, db usecases.DBTX, now time.Time) (bool, error) {
	q := "DELETE FROM sessions WHERE expires_at <= ?"
	result, err := db.ExecContext(ctx, q, now.Unix())
	if err != nil {
		return false, fmt.Errorf("%w: execute: %w", usecases.ErrInternal, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("%w: rows affected", usecases.ErrInternal)
	}
	return count > 0, nil
}
