package dbtest

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestInjector(t *testing.T) {
	ctx := context.Background()
	db, inj := Open(t)
	inj.Arm(0)
	if _, err := db.ExecContext(ctx, `SELECT 1`); err != nil {
		t.Fatal(err)
	}
	if inj.Count() != 1 {
		t.Errorf("count = %d", inj.Count())
	}

	inj.Arm(1)
	if _, err := db.ExecContext(ctx, `SELECT 1`); !errors.Is(err, ErrInjected) {
		t.Errorf("exec: %v", err)
	}
	inj.Arm(1)
	if _, err := db.QueryContext(ctx, `SELECT 1`); !errors.Is(err, ErrInjected) {
		t.Errorf("query: %v", err)
	}
	inj.Arm(1)
	if _, err := db.PrepareContext(ctx, `SELECT 1`); !errors.Is(err, ErrInjected) {
		t.Errorf("prepare: %v", err)
	}
	inj.Arm(0)
	st, err := db.PrepareContext(ctx, `SELECT 1`)
	if err != nil {
		t.Fatal(err)
	}
	_ = st.Close()
	inj.Arm(1)
	if _, err := db.BeginTx(ctx, nil); !errors.Is(err, ErrInjected) {
		t.Errorf("begin: %v", err)
	}

	// A failed commit rolls back.
	inj.Arm(3)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `CREATE TABLE x (a)`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); !errors.Is(err, ErrInjected) {
		t.Errorf("commit: %v", err)
	}
	inj.Arm(0)
	if _, err := db.ExecContext(ctx, `SELECT * FROM x`); err == nil {
		t.Error("table of the failed commit exists")
	}

	tx, err = db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	tx, err = db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	// The deprecated entry points go through the same counter.
	c, err := db.Driver().Open("")
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Close()
	raw := &conn{inner: mustInner(t), inj: inj}
	inj.Arm(1)
	if _, err := raw.Prepare(`SELECT 1`); !errors.Is(err, ErrInjected) {
		t.Errorf("Prepare: %v", err)
	}
	inj.Arm(1)
	if _, err := raw.Begin(); !errors.Is(err, ErrInjected) {
		t.Errorf("Begin: %v", err)
	}
	_ = raw.Close()
}

func mustInner(t *testing.T) innerConn {
	t.Helper()
	c, err := (&connector{dsn: ":memory:", inj: &Injector{}}).Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return c.(*conn).inner
}

func TestConnectError(t *testing.T) {
	c := &connector{dsn: "file:" + filepath.Join(t.TempDir(), "x") + "?_pragma=bogus(", inj: &Injector{}}
	if _, err := c.Connect(context.Background()); err == nil {
		t.Error("bad DSN should fail")
	}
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
	if !ft.failed {
		t.Error("a failing migration should fail the test")
	}
}

// fatalT records failures; Fatalf stops the goroutine like testing.T would.
type fatalT struct {
	testing.TB
	failed, errored bool
}

func (f *fatalT) Fatalf(string, ...any) { f.failed = true; panic("fatal") }
func (f *fatalT) Errorf(string, ...any) { f.errored = true }

func TestExhaust(t *testing.T) {
	ctx := context.Background()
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
	ctx := context.Background()
	ft := &fatalT{TB: t}
	func() {
		defer func() { _ = recover() }()
		Exhaust(ft, func(t testing.TB) (*Injector, func() error) {
			return &Injector{}, func() error { return errors.New("broken") }
		})
	}()
	if !ft.failed {
		t.Error("an operation failing on its own should be fatal")
	}

	ft = &fatalT{TB: t}
	Exhaust(ft, func(t testing.TB) (*Injector, func() error) {
		db, inj := Open(t)
		return inj, func() error {
			_, _ = db.ExecContext(ctx, `SELECT 1`) // swallowed
			return nil
		}
	})
	if !ft.errored {
		t.Error("a swallowed failure should be reported")
	}
}
