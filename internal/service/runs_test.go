package service_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
			_, err := f.svc.UpdateRun(f.ctx, c.Run.ID, service.UpdateRunInput{SessionURL: new("https://s"), Extend: time.Hour})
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
	_, err := f.svc.Claim(f.ctx, service.ClaimOptions{})
	assert.Error(t, err, "claim without agent should fail")
	got := service.BranchName(7, strings.Repeat("word ", 20))
	require.LessOrEqual(t, len(got), len("fury/TASK-7-")+40, "long branch name: %q", got)
	assert.False(t, strings.HasSuffix(got, "-"), "long branch name: %q", got)
	got = service.BranchName(7, "日本語")
	assert.Equal(t, "fury/TASK-7", got, "non-ASCII title")
	_, err = f.svc.ResolveRun(f.ctx, "TASK-x")
	assert.Error(t, err, "bad task ref should fail")
	_, err = f.svc.ResolveRun(f.ctx, "abc")
	assert.Error(t, err, "bad run ref should fail")
	c := f.claimed("x")
	r, err := f.svc.ResolveRun(f.ctx, "#1")
	require.NoError(t, err, "#1: %v", r)
	assert.Equal(t, c.Run.ID, r.ID, "#1: %v %v", r, err)
	_, err = f.svc.FinishRun(f.ctx, c.Run.ID, "", "claude")
	require.NoError(t, err)
	_, err = f.svc.UpdateRun(f.ctx, c.Run.ID, service.UpdateRunInput{})
	assert.ErrorContains(t, err, "not running", "update finished run")
}
