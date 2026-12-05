package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	"github.com/XSAM/otelsql"
	"github.com/mattn/go-sqlite3"

	"github.com/fjnkt98/tasks/internal/usecases"
)

//nolint:nonamedreturns // named err lets defer Close the DB on later failure and join that error
func NewDB(ctx context.Context, dsn string) (db *sql.DB, err error) {
	dsn, err = EnforceForeignKeys(dsn)
	if err != nil {
		return nil, fmt.Errorf("%w: enforce foreign keys: %w", usecases.ErrInternal, err)
	}

	db, err = otelsql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("%w: open database: %w", usecases.ErrInternal, err)
	}
	defer func(db *sql.DB) {
		if err != nil {
			err = errors.Join(err, db.Close())
		}
	}(db)

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("%w: ping database: %w", usecases.ErrInternal, err)
	}

	return db, nil
}

func EnforceForeignKeys(dsn string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("%w: parse database URL: %w", usecases.ErrInvalidArgument, err)
	}

	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", fmt.Errorf("%w: parse query parameters: %w", usecases.ErrInvalidArgument, err)
	}

	q.Del("_foreign_keys")
	q.Set("_fk", "1")
	u.RawQuery = q.Encode()

	return u.String(), nil
}

func isUniqueConstraintError(err error) bool {
	var sqliteErr sqlite3.Error
	return errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique
}
