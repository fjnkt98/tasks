package usecases

import (
	"database/sql"
	"errors"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openTxTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite3", t.TempDir()+"/tx.db")
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, db.Close())
	})

	_, err = db.Exec(`CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`)
	require.NoError(t, err)
	return db
}

func TestWithTx(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		fn      func(*sql.Tx) (string, error)
		want    string
		wantErr error
		wantRow bool
	}{
		{
			name: "ok: コールバックが成功すると、値が返り書き込みが残る",
			fn: func(tx *sql.Tx) (string, error) {
				if _, err := tx.Exec(`INSERT INTO items (name) VALUES (?)`, "ok"); err != nil {
					return "", err
				}
				return "ok", nil
			},
			want:    "ok",
			wantErr: nil,
			wantRow: true,
		},
		{
			name: "ng: コールバックが失敗すると、書き込みが残らない",
			fn: func(tx *sql.Tx) (string, error) {
				if _, err := tx.Exec(`INSERT INTO items (name) VALUES (?)`, "ng"); err != nil {
					return "", err
				}
				return "", errors.New("callback failed")
			},
			want:    "",
			wantErr: errors.New("callback failed"),
			wantRow: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openTxTestDB(t)
			got, err := withTx(t.Context(), db, tt.fn)
			if tt.wantErr != nil {
				require.EqualError(t, err, tt.wantErr.Error())
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.want, got)

			var count int
			require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM items`).Scan(&count))
			if tt.wantRow {
				assert.Equal(t, 1, count)
			} else {
				assert.Equal(t, 0, count)
			}
		})
	}
}

func TestWithTxErr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		fn      func(*sql.Tx) error
		wantErr bool
		wantRow bool
	}{
		{
			name: "ok: コールバックが成功すると、書き込みが残る",
			fn: func(tx *sql.Tx) error {
				_, err := tx.Exec(`INSERT INTO items (name) VALUES (?)`, "ok")
				return err
			},
			wantErr: false,
			wantRow: true,
		},
		{
			name: "ng: コールバックが失敗すると、書き込みが残らない",
			fn: func(tx *sql.Tx) error {
				if _, err := tx.Exec(`INSERT INTO items (name) VALUES (?)`, "ng"); err != nil {
					return err
				}
				return errors.New("callback failed")
			},
			wantErr: true,
			wantRow: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := openTxTestDB(t)
			err := withTxErr(t.Context(), db, tt.fn)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			var count int
			require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM items`).Scan(&count))
			if tt.wantRow {
				assert.Equal(t, 1, count)
			} else {
				assert.Equal(t, 0, count)
			}
		})
	}
}
