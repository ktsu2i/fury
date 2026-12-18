// Package service implements fury's use cases. It owns transaction
// boundaries; the CLI and HTTP server call only this package.
package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

// Service is the entry point to all reads and writes.
type Service struct {
	db  *sql.DB
	q   *sqlc.Queries
	Now func() time.Time
}

// New wraps an open, migrated database.
func New(db *sql.DB) *Service {
	return &Service{db: db, q: sqlc.New(db), Now: time.Now}
}

// DB exposes the handle for components that watch for changes.
func (s *Service) DB() *sql.DB { return s.db }

var batchSeq atomic.Int64

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("not found")

func (s *Service) now() string { return domain.FormatTime(s.Now()) }

// txn is a write transaction: the sqlc queries plus raw access for the few
// statements sqlc cannot type (FTS5 rowid, dynamic filters).
type txn struct {
	*sqlc.Queries
	ex    sqlc.DBTX
	batch string // shared by the events of this transaction
}

// tx runs fn in one write transaction (BEGIN IMMEDIATE, see store.DSN).
func (s *Service) tx(ctx context.Context, fn func(q txn) error) error {
	t, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	batch := fmt.Sprintf("%s-%d", s.now(), batchSeq.Add(1))
	if err := fn(txn{Queries: s.q.WithTx(t), ex: t, batch: batch}); err != nil {
		return errors.Join(err, t.Rollback())
	}
	if err := t.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func notFound(err error, format string, a ...any) error {
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%s: %w", fmt.Sprintf(format, a...), ErrNotFound)
	}
	return err
}

// reindex rebuilds the full-text search row of a task.
func reindex(ctx context.Context, ex sqlc.DBTX, taskID int64) error {
	if _, err := ex.ExecContext(ctx, `DELETE FROM task_search WHERE rowid = ?`, taskID); err != nil {
		return fmt.Errorf("update search index: %w", err)
	}
	_, err := ex.ExecContext(ctx, `
INSERT INTO task_search (rowid, title, body, notes)
SELECT t.id, t.title, t.body,
       coalesce((SELECT group_concat(n.body, char(10)) FROM task_notes n WHERE n.task_id = t.id), '')
FROM tasks t WHERE t.id = ?`, taskID)
	if err != nil {
		return fmt.Errorf("update search index: %w", err)
	}
	return nil
}

// scanAll reads every row of a query with scan.
func scanAll[T any](rows *sql.Rows, err error, scan func(*sql.Rows, *T) error) ([]T, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []T
	for rows.Next() {
		var v T
		if err := scan(rows, &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// endActiveRun ends the running Run holding a task, if there is one.
func (s *Service) endActiveRun(ctx context.Context, q txn, taskID int64, state string) error {
	run, err := q.GetActiveRunForTask(ctx, taskID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = q.EndRun(ctx, sqlc.EndRunParams{State: state, EndedAt: sqlNullString(s.now()), ID: run.ID})
	return err
}

func sqlNullInt(v int64) sql.NullInt64 { return sql.NullInt64{Int64: v, Valid: v != 0} }

func sqlNullString(v string) sql.NullString { return sql.NullString{String: v, Valid: v != ""} }

// DefaultLease is how long a claim holds a task before it counts as stalled
// unless the Agent extends it (fury run update --extend).
const DefaultLease = time.Hour
