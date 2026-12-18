package dbtest

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInjector(t *testing.T) {
	ctx := t.Context()
	db, inj := Open(t)
	inj.Arm(0)
	_, err := db.ExecContext(ctx, `SELECT 1`)
	require.NoError(t, err)
	assert.Equal(t, 1, inj.Count(), "count")

	inj.Arm(1)
	_, err = db.ExecContext(ctx, `SELECT 1`)
	assert.ErrorIs(t, err, ErrInjected, "exec")
	inj.Arm(1)
	rows, err := db.QueryContext(ctx, `SELECT 1`)
	assert.ErrorIs(t, err, ErrInjected, "query")
	if err == nil {
		defer rows.Close()
		assert.NoError(t, rows.Err())
	}
	inj.Arm(1)
	bad, err := db.PrepareContext(ctx, `SELECT 1`)
	assert.ErrorIs(t, err, ErrInjected, "prepare")
	if err == nil {
		defer bad.Close()
	}
	inj.Arm(0)
	st, err := db.PrepareContext(ctx, `SELECT 1`)
	require.NoError(t, err)
	defer st.Close()
	inj.Arm(1)
	_, err = db.BeginTx(ctx, nil)
	assert.ErrorIs(t, err, ErrInjected, "begin")

	// A failed commit rolls back.
	inj.Arm(3)
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `CREATE TABLE x (a)`)
	require.NoError(t, err)
	err = tx.Commit()
	assert.ErrorIs(t, err, ErrInjected, "commit")
	inj.Arm(0)
	_, err = db.ExecContext(ctx, `SELECT * FROM x`)
	assert.Error(t, err, "table of the failed commit exists")

	tx, err = db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, tx.Rollback())
	tx, err = db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	// The deprecated entry points go through the same counter.
	c, err := db.Driver().Open("")
	require.NoError(t, err)
	_ = c.Close()
	raw := &conn{inner: mustInner(t), inj: inj}
	inj.Arm(1)
	_, err = raw.Prepare(`SELECT 1`)
	assert.ErrorIs(t, err, ErrInjected, "Prepare")
	inj.Arm(1)
	_, err = raw.Begin()
	assert.ErrorIs(t, err, ErrInjected, "Begin")
	_ = raw.Close()
}

func mustInner(t *testing.T) innerConn {
	t.Helper()
	c, err := (&connector{dsn: ":memory:", inj: &Injector{}}).Connect(t.Context())
	require.NoError(t, err)
	return c.(*conn).inner
}

func TestConnectError(t *testing.T) {
	c := &connector{dsn: "file:" + filepath.Join(t.TempDir(), "x") + "?_pragma=bogus(", inj: &Injector{}}
	_, err := c.Connect(t.Context())
	assert.Error(t, err, "bad DSN should fail")
}

func TestOpenMigrateError(t *testing.T) {
	// goose retries its first statements for seconds; later ones fail at once.
	ft := &fatalT{TB: t}
	for k := 6; k < 30 && !ft.failed; k++ {
		func() {
			defer func() { _ = recover() }()
			open(ft, &Injector{failAt: k})
		}()
	}
	assert.True(t, ft.failed, "a failing migration should fail the test")
}

// fatalT records failures; FailNow stops the goroutine like testing.T would.
type fatalT struct {
	testing.TB
	failed, errored bool
}

func (f *fatalT) FailNow()              { f.failed = true; panic("fatal") }
func (f *fatalT) Errorf(string, ...any) { f.errored = true }

func TestExhaust(t *testing.T) {
	ctx := t.Context()
	Exhaust(t, func(t testing.TB) (*Injector, func() error) {
		db, inj := Open(t)
		return inj, func() error {
			if _, err := db.ExecContext(ctx, `SELECT 1`); err != nil {
				return err
			}
			_, err := db.ExecContext(ctx, `SELECT 2`)
			return err
		}
	})
}

func TestExhaustReportsProblems(t *testing.T) {
	ctx := t.Context()
	ft := &fatalT{TB: t}
	func() {
		defer func() { _ = recover() }()
		Exhaust(ft, func(t testing.TB) (*Injector, func() error) {
			return &Injector{}, func() error { return errors.New("broken") }
		})
	}()
	assert.True(t, ft.failed, "an operation failing on its own should be fatal")

	ft = &fatalT{TB: t}
	Exhaust(ft, func(t testing.TB) (*Injector, func() error) {
		db, inj := Open(t)
		return inj, func() error {
			_, _ = db.ExecContext(ctx, `SELECT 1`) // swallowed
			return nil
		}
	})
	assert.True(t, ft.errored, "a swallowed failure should be reported")
}
