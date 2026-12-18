package dbtest

import (
	"context"
	"database/sql/driver"
	"testing"

	"github.com/stretchr/testify/require"
)

// Connect opens a connection to dsn through a counting connector.
func Connect(ctx context.Context, dsn string) (driver.Conn, error) {
	return (&connector{dsn: dsn, inj: &Injector{}}).Connect(ctx)
}

// Conn is the fault-injecting driver connection.
type Conn = conn

// NewConn is a connection to a fresh in-memory database that fails as inj
// says, for the deprecated driver.Conn entry points.
func NewConn(t testing.TB, inj *Injector) *Conn {
	t.Helper()
	c, err := Connect(t.Context(), ":memory:")
	require.NoError(t, err)
	return &conn{inner: c.(*conn).inner, inj: inj}
}

// OpenFailingAt opens a database whose k-th statement fails.
func OpenFailingAt(t testing.TB, k int) { open(t, &Injector{failAt: k}) }
