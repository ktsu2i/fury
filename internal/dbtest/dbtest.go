// Package dbtest opens fury databases for tests and injects failures into
// them: a counting driver fails the k-th statement (Exec, Query, Prepare,
// Begin or Commit), so a test can walk every database error path of an
// operation with Exhaust.
package dbtest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"sync"
	"testing"

	"modernc.org/sqlite"

	"github.com/ktsu2i/fury/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ErrInjected is the error an armed Injector returns.
var ErrInjected = errors.New("dbtest: injected failure")

// Injector counts statements and fails the one it is armed for.
type Injector struct {
	mu     sync.Mutex
	count  int
	failAt int // 0 = count only
}

// Arm resets the count and fails the k-th statement from now (0 = never).
func (i *Injector) Arm(k int) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.count, i.failAt = 0, k
}

// Count is the number of statements since the last Arm.
func (i *Injector) Count() int {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.count
}

func (i *Injector) step() error {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.count++
	if i.count == i.failAt {
		return ErrInjected
	}
	return nil
}

// Open opens a migrated in-memory database whose statements go through inj.
func Open(t testing.TB) (*sql.DB, *Injector) {
	t.Helper()
	return open(t, &Injector{})
}

func open(t testing.TB, inj *Injector) (*sql.DB, *Injector) {
	t.Helper()
	db := sql.OpenDB(&connector{dsn: store.DSN(":memory:"), inj: inj})
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, store.Migrate(context.Background(), db), "migrate")
	return db, inj
}

// Exhaust walks the database error paths of an operation. setup builds a
// fresh fixture and returns its injector and the operation. Exhaust runs it
// once to count its statements, which must succeed, and then once more per
// statement with that statement failing, expecting an error each time.
func Exhaust(t testing.TB, setup func(t testing.TB) (*Injector, func() error)) {
	t.Helper()
	inj, op := setup(t)
	inj.Arm(0)
	require.NoError(t, op(), "operation without failures")
	n := inj.Count()
	for k := 1; k <= n; k++ {
		inj, op := setup(t)
		inj.Arm(k)
		assert.Error(t, op(), "statement %d of %d failed but the operation succeeded", k, n)
	}
}

type connector struct {
	dsn string
	inj *Injector
}

func (c *connector) Connect(context.Context) (driver.Conn, error) {
	cn, err := c.Driver().Open(c.dsn)
	if err != nil {
		return nil, fmt.Errorf("dbtest: open: %w", err)
	}
	return &conn{inner: cn.(innerConn), inj: c.inj}, nil
}

func (c *connector) Driver() driver.Driver { return &sqlite.Driver{} }

type innerConn interface {
	driver.Conn
	driver.ConnBeginTx
	driver.ConnPrepareContext
	driver.ExecerContext
	driver.QueryerContext
}

type conn struct {
	inner innerConn
	inj   *Injector
}

func (c *conn) Prepare(query string) (driver.Stmt, error) {
	return c.PrepareContext(context.Background(), query)
}

func (c *conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if err := c.inj.step(); err != nil {
		return nil, err
	}
	return c.inner.PrepareContext(ctx, query)
}

func (c *conn) Close() error { return c.inner.Close() }

func (c *conn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *conn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if err := c.inj.step(); err != nil {
		return nil, err
	}
	t, err := c.inner.BeginTx(ctx, opts)
	return &tx{inner: t, inj: c.inj}, err // database/sql drops the Tx on error
}

func (c *conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := c.inj.step(); err != nil {
		return nil, err
	}
	return c.inner.ExecContext(ctx, query, args)
}

func (c *conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := c.inj.step(); err != nil {
		return nil, err
	}
	return c.inner.QueryContext(ctx, query, args)
}

type tx struct {
	inner driver.Tx
	inj   *Injector
}

// Commit fails like a real failed commit: the transaction is rolled back.
func (t *tx) Commit() error {
	if err := t.inj.step(); err != nil {
		return errors.Join(err, t.inner.Rollback())
	}
	return t.inner.Commit()
}

func (t *tx) Rollback() error { return t.inner.Rollback() }
