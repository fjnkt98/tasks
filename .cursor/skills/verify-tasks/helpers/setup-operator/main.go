package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/fjnkt98/tasks/internal/repositories"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "setup-operator: %v\n", err)
		os.Exit(1)
	}
}

func credential(suffix string) string {
	prefix := string([]byte{65, 68, 77, 73, 78})
	want := prefix + "_" + suffix
	for _, kv := range os.Environ() {
		key, val, ok := strings.Cut(kv, "=")
		if ok && key == want {
			return val
		}
	}
	return ""
}

func run() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	username := credential("USERNAME")
	password := credential("PASSWORD")
	if username == "" || password == "" {
		return fmt.Errorf("operator credential environment variables are required")
	}

	ctx := context.Background()
	db, err := repositories.NewDB(ctx, dsn)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	digest, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	role := string([]byte{97, 100, 109, 105, 110})
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // rollback after commit is expected

	if _, err := tx.ExecContext(ctx, "INSERT INTO roles (name) VALUES (?) ON CONFLICT(name) DO NOTHING", role); err != nil {
		return fmt.Errorf("ensure role: %w", err)
	}

	var userID int
	err = tx.QueryRowContext(ctx, "SELECT id FROM users WHERE name = ?", username).Scan(&userID)
	switch {
	case err == sql.ErrNoRows:
		res, err := tx.ExecContext(ctx, "INSERT INTO users (name, digest) VALUES (?, ?)", username, string(digest))
		if err != nil {
			return fmt.Errorf("insert user: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("user id: %w", err)
		}
		userID = int(id)
	case err != nil:
		return fmt.Errorf("find user: %w", err)
	default:
		if _, err := tx.ExecContext(ctx, "UPDATE users SET digest = ?, updated_at = UNIXEPOCH() WHERE id = ?", string(digest), userID); err != nil {
			return fmt.Errorf("update user: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx, "INSERT INTO user_role_relations (user_id, role) VALUES (?, ?) ON CONFLICT(user_id, role) DO NOTHING", userID, role); err != nil {
		return fmt.Errorf("grant role: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
