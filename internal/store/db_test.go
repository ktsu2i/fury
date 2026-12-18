package store_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ktsu2i/fury/internal/store"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenMigrates(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "sub", "fury.db")
	db, err := store.Open(ctx, path)
	require.NoError(t, err)
	defer db.Close()

	var mode string
	require.NoError(t, db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode))
	assert.Equal(t, "wal", mode, "journal_mode = %q, want wal", mode)
	var fk int
	require.NoError(t, db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&fk))
	assert.Equal(t, 1, fk, "foreign_keys = %d, want 1", fk)
	// trigram FTS5 is available
	_, err = db.ExecContext(ctx, "INSERT INTO task_search(rowid, title, body, notes) VALUES (1, 'Refresh Token', '', '')")
	require.NoError(t, err)
	var n int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM task_search WHERE task_search MATCH 'fresh'").Scan(&n))
	assert.Equal(t, 1, n, "trigram match = %d, want 1", n)
	db.Close()

	// Reopening is a no-op migration.
	db2, err := store.Open(ctx, path)
	require.NoError(t, err)
	db2.Close()
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("FURY_DB", "")
	t.Setenv("FURY_HOME", "/h")
	p, _ := store.DefaultPath()
	assert.Equal(t, filepath.Join("/h", "fury.db"), p, "FURY_HOME")
	t.Setenv("FURY_HOME", "")
	t.Setenv("HOME", "/home/u")
	p, _ = store.DefaultPath()
	assert.Equal(t, filepath.Join("/home/u", ".fury", "fury.db"), p, "HOME")
	t.Setenv("HOME", "")
	_, err := store.DefaultPath()
	assert.Error(t, err, "no home directory should fail")
}

func TestOpenErrors(t *testing.T) {
	ctx := t.Context()
	db, err := store.Open(ctx, ":memory:")
	require.NoError(t, err)
	db.Close()

	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, []byte("not a database, not at all, really not"), 0o600))
	_, err = store.Open(ctx, filepath.Join(file, "fury.db"))
	assert.Error(t, err, "a database under a file should fail")
	_, err = store.Open(ctx, file)
	assert.Error(t, err, "a file that is not a database should fail")
	err = store.Migrate(ctx, nil)
	assert.Error(t, err, "migrating no database should fail")
}
