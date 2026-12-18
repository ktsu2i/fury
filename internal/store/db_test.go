package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenMigrates(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "sub", "fury.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var mode string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if mode != "wal" {
		t.Errorf("journal_mode = %q, want wal", mode)
	}
	var fk int
	if err := db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&fk); err != nil {
		t.Fatal(err)
	}
	if fk != 1 {
		t.Errorf("foreign_keys = %d, want 1", fk)
	}
	// trigram FTS5 is available
	if _, err := db.ExecContext(ctx, "INSERT INTO task_search(rowid, title, body, notes) VALUES (1, 'Refresh Token', '', '')"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM task_search WHERE task_search MATCH 'fresh'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("trigram match = %d, want 1", n)
	}
	db.Close()

	// Reopening is a no-op migration.
	db2, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	db2.Close()
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("FURY_DB", "")
	t.Setenv("FURY_HOME", "/h")
	if p, _ := DefaultPath(); p != filepath.Join("/h", "fury.db") {
		t.Errorf("FURY_HOME: %s", p)
	}
	t.Setenv("FURY_HOME", "")
	t.Setenv("HOME", "/home/u")
	if p, _ := DefaultPath(); p != filepath.Join("/home/u", ".fury", "fury.db") {
		t.Errorf("HOME: %s", p)
	}
	t.Setenv("HOME", "")
	if _, err := DefaultPath(); err == nil {
		t.Error("no home directory should fail")
	}
}

func TestOpenErrors(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()

	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("not a database, not at all, really not"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(ctx, filepath.Join(file, "fury.db")); err == nil {
		t.Error("a database under a file should fail")
	}
	if _, err := Open(ctx, file); err == nil {
		t.Error("a file that is not a database should fail")
	}
	if err := Migrate(ctx, nil); err == nil {
		t.Error("migrating no database should fail")
	}
}
