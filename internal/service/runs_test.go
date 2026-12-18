package service_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/service"
)

func TestRunsDatabaseFailures(t *testing.T) {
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
			_, err := f.svc.UpdateRun(f.ctx, c.Run.ID, service.UpdateRunInput{SessionURL: ptr("https://s"), Extend: time.Hour})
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
}

func TestRunEdges(t *testing.T) {
	f := newFx(t)
	if _, err := f.svc.Claim(f.ctx, service.ClaimOptions{}); err == nil {
		t.Error("claim without agent should fail")
	}
	if got := service.BranchName(7, strings.Repeat("word ", 20)); len(got) > len("fury/TASK-7-")+40 || strings.HasSuffix(got, "-") {
		t.Errorf("long branch name: %q", got)
	}
	if got := service.BranchName(7, "日本語"); got != "fury/TASK-7" {
		t.Errorf("non-ASCII title: %q", got)
	}
	if _, err := f.svc.ResolveRun(f.ctx, "TASK-x"); err == nil {
		t.Error("bad task ref should fail")
	}
	if _, err := f.svc.ResolveRun(f.ctx, "abc"); err == nil {
		t.Error("bad run ref should fail")
	}
	c := f.claimed("x")
	if r, err := f.svc.ResolveRun(f.ctx, "#1"); err != nil || r.ID != c.Run.ID {
		t.Errorf("#1: %v %v", r, err)
	}
	if _, err := f.svc.FinishRun(f.ctx, c.Run.ID, "", "claude"); err != nil {
		t.Fatal(err)
	}
	_, err := f.svc.UpdateRun(f.ctx, c.Run.ID, service.UpdateRunInput{})
	wantErr(t, "update finished run", err, "not running")
}
