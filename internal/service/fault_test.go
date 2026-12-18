package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/dbtest"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
)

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

func TestDatabaseFailures(t *testing.T) {
	str := func(s string) *string { return &s }

	exhaust(t, "GetTask", func(t testing.TB) (*fx, func() error) {
		f, tk := rich(t)
		return f, func() error { _, err := f.svc.GetTask(f.ctx, tk.Number); return err }
	})
	exhaust(t, "CreateTask", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		return f, func() error {
			_, err := f.svc.CreateTask(f.ctx, f.repo, f.cfg, service.CreateTaskInput{Title: "x", Labels: []string{"type:bug"}}, "me")
			return err
		}
	})
	exhaust(t, "UpdateTask", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		tk := f.task("x", "inbox")
		return f, func() error {
			_, err := f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Title: str("y"), AddLabels: []string{"area:ui"}}, "me")
			return err
		}
	})
	exhaust(t, "AppendNote", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		tk := f.task("x", "inbox")
		return f, func() error { _, err := f.svc.AppendNote(f.ctx, tk.Number, "n", "me"); return err }
	})
	exhaust(t, "ListTasks", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		return f, func() error {
			_, err := f.svc.ListTasks(f.ctx, service.ListOptions{RepositoryID: f.repo.ID, Query: "rich"})
			return err
		}
	})
	exhaust(t, "SearchTasks", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		return f, func() error {
			_, err := f.svc.SearchTasks(f.ctx, service.SearchOptions{Words: []string{"rich"}})
			return err
		}
	})
	exhaust(t, "EnsureRepository", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		return f, func() error {
			_, err := f.svc.EnsureRepository(f.ctx, config.Repo{RemoteURL: "github.com/k/s", Owner: "k", Name: "s"}, f.cfg)
			return err
		}
	})
	exhaust(t, "FindRepository", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		return f, func() error {
			if _, err := f.svc.FindRepository(f.ctx, "k/r"); err != nil {
				return err
			}
			_, err := f.svc.FindRepository(f.ctx, "r")
			return err
		}
	})
	exhaust(t, "GetRepository", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		return f, func() error { _, err := f.svc.GetRepository(f.ctx, f.repo.ID); return err }
	})
	exhaust(t, "ListRepositories", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		return f, func() error { _, err := f.svc.ListRepositories(f.ctx); return err }
	})
	exhaust(t, "CountByRepository", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		return f, func() error { _, err := f.svc.CountByRepository(f.ctx); return err }
	})
	exhaust(t, "Approve", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		tk := f.task("x", "inbox")
		return f, func() error { _, err := f.svc.Approve(f.ctx, []int64{tk.Number}, "me"); return err }
	})
	exhaust(t, "Dismiss", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		tk := f.task("x", "inbox")
		return f, func() error { _, err := f.svc.Dismiss(f.ctx, []int64{tk.Number}, "dup", "me"); return err }
	})
	exhaust(t, "Requeue", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		c := f.claimed("x")
		return f, func() error { _, err := f.svc.Requeue(f.ctx, []int64{c.Task.Number}, "me"); return err }
	})
	exhaust(t, "MarkSeen", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		tk := f.task("x", "inbox")
		return f, func() error { _, err := f.svc.MarkSeen(f.ctx, []int64{tk.Number}, true); return err }
	})
	exhaust(t, "Claim", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		f.task("x", "todo")
		return f, func() error {
			_, err := f.svc.Claim(f.ctx, service.ClaimOptions{RepositoryID: f.repo.ID, Agent: "claude"})
			return err
		}
	})
	exhaust(t, "ClaimByID", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		tk := f.task("x", "todo")
		return f, func() error {
			_, err := f.svc.Claim(f.ctx, service.ClaimOptions{TaskID: tk.Number, Agent: "claude"})
			return err
		}
	})
	exhaust(t, "ResolveRun", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		c := f.claimed("x")
		return f, func() error { _, err := f.svc.ResolveRun(f.ctx, c.Task.ID); return err }
	})
	exhaust(t, "UpdateRun", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		c := f.claimed("x")
		return f, func() error {
			_, err := f.svc.UpdateRun(f.ctx, c.Run.ID, service.UpdateRunInput{SessionURL: str("https://s"), Extend: time.Hour})
			return err
		}
	})
	exhaust(t, "FinishRun", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		c := f.claimed("x")
		return f, func() error { _, err := f.svc.FinishRun(f.ctx, c.Run.ID, "done", "claude"); return err }
	})
	exhaust(t, "ReleaseRun", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		c := f.claimed("x")
		return f, func() error { _, err := f.svc.ReleaseRun(f.ctx, c.Run.ID, "stuck", "claude"); return err }
	})
	exhaust(t, "ListRuns", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		f.claimed("x")
		return f, func() error { _, err := f.svc.ListRuns(f.ctx, true, f.repo.ID, 10); return err }
	})
	exhaust(t, "Undo", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		a, b := f.task("a", "inbox", "type:bug"), f.task("b", "inbox")
		_, err := f.svc.Dismiss(f.ctx, []int64{a.Number, b.Number}, "dup", "me")
		f.must(err)
		_, err = f.svc.UpdateTask(f.ctx, a.Number, f.cfg, service.UpdateTaskInput{Priority: str("high")}, "me")
		f.must(err)
		return f, func() error {
			if _, err := f.svc.Undo(f.ctx, "me"); err != nil {
				return err
			}
			_, err := f.svc.Undo(f.ctx, "me")
			return err
		}
	})
	exhaust(t, "ToggleChecklist", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		tk := f.task("x", "inbox")
		return f, func() error { _, err := f.svc.ToggleChecklist(f.ctx, tk.Number, 1, true); return err }
	})
	exhaust(t, "ListPRs", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		return f, func() error {
			_, err := f.svc.ListPRs(f.ctx, service.PRListOptions{RepositoryID: f.repo.ID})
			return err
		}
	})
	exhaust(t, "GetPR", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		return f, func() error { _, err := f.svc.GetPR(f.ctx, f.repo.ID, 1); return err }
	})
	exhaust(t, "LinkPR", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		other := f.task("other", "todo")
		return f, func() error {
			_, _, err := f.svc.LinkPR(f.ctx, f.repo.ID, 1, other.Number, false)
			return err
		}
	})
	exhaust(t, "UnlinkPR", func(t testing.TB) (*fx, func() error) {
		f, tk := rich(t)
		return f, func() error {
			_, _, err := f.svc.LinkPR(f.ctx, f.repo.ID, 1, tk.Number, true)
			return err
		}
	})
	exhaust(t, "SyncPRs", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		merged, closed := f.claimed("merged"), f.claimed("closed")
		_, err := f.svc.SyncPRs(f.ctx, &fakeGH{prs: []github.PR{pr(2, "open", closed.Run.Branch, "")}}, f.repo.ID, true)
		f.must(err)
		gh := &fakeGH{prs: []github.PR{
			pr(1, "merged", "x", "Task-ID: "+merged.Task.ID),
			pr(2, "closed", closed.Run.Branch, ""),
		}}
		return f, func() error { _, err := f.svc.SyncPRs(f.ctx, gh, f.repo.ID, false); return err }
	})
}
