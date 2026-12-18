package service_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequeueReleasesRun(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "fury.db"))
	require.NoError(t, err)
	defer db.Close()
	svc := service.New(db)
	cfg := config.Default()
	repo, err := svc.EnsureRepository(ctx, config.Repo{RemoteURL: "github.com/k/r", Owner: "k", Name: "r"}, cfg)
	require.NoError(t, err)
	task, err := svc.CreateTask(ctx, repo, cfg, service.CreateTaskInput{Title: "x", Status: "todo"}, "me")
	require.NoError(t, err)
	_, err = svc.Claim(ctx, service.ClaimOptions{TaskID: task.Number, Agent: "claude", Lease: time.Millisecond})
	require.NoError(t, err)
	time.Sleep(5 * time.Millisecond)
	got, _ := svc.GetTask(ctx, task.Number)
	require.True(t, got.Stalled, "expired lease without PR should be stalled: %+v", got)
	_, err = svc.Requeue(ctx, []int64{task.Number}, "me")
	require.NoError(t, err)
	got, _ = svc.GetTask(ctx, task.Number)
	require.Equal(t, "todo", got.Status, "requeue: %+v run %+v", got, got.Run)
	require.NotNil(t, got.Run, "requeue: %+v run", got)
	assert.Equal(t, "released", got.Run.State, "requeue: %+v run %+v", got, got.Run)
	// The task can be claimed again.
	_, err = svc.Claim(ctx, service.ClaimOptions{Agent: "claude"})
	assert.NoError(t, err, "reclaim")
}

func TestTriageDatabaseFailures(t *testing.T) {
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
}

func TestTriageEdges(t *testing.T) {
	f := newFx(t)
	_, err := f.svc.Approve(f.ctx, nil, "me")
	assert.Error(t, err, "no ids should fail")
	todo, inbox := f.task("t", "todo"), f.task("i", "inbox")
	// Approving a todo task is a no-op; requeueing an inbox task is not allowed.
	_, err = f.svc.Approve(f.ctx, []int64{todo.Number, inbox.Number}, "me")
	assert.NoError(t, err)
	_, err = f.svc.Requeue(f.ctx, []int64{f.task("x", "inbox").Number}, "me")
	assert.ErrorContains(t, err, "cannot requeue", "requeue inbox")
	n, err := f.svc.MarkSeen(f.ctx, nil, true)
	require.Equal(t, 0, n, "MarkSeen none: %d %v", n, err)
	assert.NoError(t, err, "MarkSeen none: %d", n)
	n, err = f.svc.MarkSeen(f.ctx, []int64{todo.Number}, false)
	require.Equal(t, 1, n, "MarkSeen unread: %d %v", n, err)
	assert.NoError(t, err, "MarkSeen unread: %d", n)
}
