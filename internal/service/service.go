// Package service implements fury's use cases. It owns transaction
// boundaries; the CLI and HTTP server call only this package.
package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("not found")

func (s *Service) now() string { return domain.FormatTime(s.Now()) }

// tx runs fn in one write transaction (BEGIN IMMEDIATE, see store.DSN).
func (s *Service) tx(ctx context.Context, fn func(q *sqlc.Queries) error) error {
	t, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err := fn(s.q.WithTx(t)); err != nil {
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
