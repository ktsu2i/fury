package service_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/dbtest"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
)

func wantErr(t *testing.T, name string, err error, sub string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), sub) {
		t.Errorf("%s: got %v, want an error containing %q", name, err, sub)
	}
}

func ptr(s string) *string { return &s }

// fx is a service on a fault-injecting database with one repository.
type fx struct {
	t    testing.TB
	ctx  context.Context
	svc  *service.Service
	inj  *dbtest.Injector
	cfg  *config.Config
	repo service.Repository
}

func testConfig() *config.Config {
	cfg := config.Default()
	cfg.Labels = []config.LabelGroup{
		{Name: "type", Values: []config.LabelValue{{Name: "bug"}, {Name: "feature"}}},
		{Name: "area", Single: true, Values: []config.LabelValue{{Name: "ui"}, {Name: "api"}}},
	}
	return cfg
}

func newFx(t testing.TB) *fx {
	t.Helper()
	db, inj := dbtest.Open(t)
	f := &fx{t: t, ctx: context.Background(), svc: service.New(db), inj: inj, cfg: testConfig()}
	f.repo = f.must1(f.svc.EnsureRepository(f.ctx, config.Repo{RemoteURL: "github.com/k/r", Owner: "k", Name: "r", Root: t.TempDir()}, f.cfg))
	return f
}

func (f *fx) must(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fx) must1(r service.Repository, err error) service.Repository {
	f.t.Helper()
	f.must(err)
	return r
}

// task creates a task; status is inbox or todo.
func (f *fx) task(title, status string, labels ...string) service.Task {
	f.t.Helper()
	tk, err := f.svc.CreateTask(f.ctx, f.repo, f.cfg, service.CreateTaskInput{Title: title, Status: status, Labels: labels, Body: "- [ ] a\n- [ ] b"}, "me")
	f.must(err)
	return tk
}

// claimed creates a todo task and claims it.
func (f *fx) claimed(title string) service.Claimed {
	f.t.Helper()
	tk := f.task(title, "todo")
	c, err := f.svc.Claim(f.ctx, service.ClaimOptions{TaskID: tk.Number, Agent: "claude"})
	f.must(err)
	return c
}

// fakeGH serves a fixed PR list.
type fakeGH struct {
	prs []github.PR
	err error
}

func (g *fakeGH) FetchPRs(context.Context, string, string, github.FetchOptions) ([]github.PR, string, error) {
	return append([]github.PR(nil), g.prs...), "k", g.err
}

func pr(n int64, state, head, body string) github.PR {
	now := time.Now()
	return github.PR{Number: n, Title: "pr", URL: "https://x/pr", State: state, HeadRef: head, Body: body,
		CIState: "success", Mergeable: "mergeable", CreatedAt: now, UpdatedAt: now}
}

// rich is a fixture with a task that has labels, a note, a run and a PR.
func rich(t testing.TB) (*fx, service.Task) {
	f := newFx(t)
	c := f.claimed("rich")
	_, err := f.svc.AppendNote(f.ctx, c.Task.Number, "note", "me")
	f.must(err)
	_, err = f.svc.UpdateTask(f.ctx, c.Task.Number, f.cfg, service.UpdateTaskInput{AddLabels: []string{"type:bug"}}, "me")
	f.must(err)
	_, err = f.svc.SyncPRs(f.ctx, &fakeGH{prs: []github.PR{pr(1, "open", c.Run.Branch, "")}}, f.repo.ID, true)
	f.must(err)
	return f, c.Task
}

func exhaust(t *testing.T, name string, setup func(t testing.TB) (*fx, func() error)) {
	t.Run(name, func(t *testing.T) {
		dbtest.Exhaust(t, func(t testing.TB) (*dbtest.Injector, func() error) {
			f, op := setup(t)
			return f.inj, op
		})
	})
}

func TestScanAllScanError(t *testing.T) {
	db, _ := dbtest.Open(t)
	rows, err := db.QueryContext(context.Background(), `SELECT 'not a number'`)
	if _, err := service.ScanAll(rows, err, func(rows *sql.Rows, n *int64) error { return rows.Scan(n) }); err == nil {
		t.Error("a failing scan should fail")
	}
}
