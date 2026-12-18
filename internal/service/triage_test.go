package service_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/store"
)

func TestRequeueReleasesRun(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "fury.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := service.New(db)
	cfg := config.Default()
	repo, err := svc.EnsureRepository(ctx, config.Repo{RemoteURL: "github.com/k/r", Owner: "k", Name: "r"}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateTask(ctx, repo, cfg, service.CreateTaskInput{Title: "x", Status: "todo"}, "me")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Claim(ctx, service.ClaimOptions{TaskID: task.Number, Agent: "claude", Lease: time.Millisecond}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	got, _ := svc.GetTask(ctx, task.Number)
	if !got.Stalled {
		t.Fatalf("expired lease without PR should be stalled: %+v", got)
	}
	if _, err := svc.Requeue(ctx, []int64{task.Number}, "me"); err != nil {
		t.Fatal(err)
	}
	got, _ = svc.GetTask(ctx, task.Number)
	if got.Status != "todo" || got.Run == nil || got.Run.State != "released" {
		t.Errorf("requeue: %+v run %+v", got, got.Run)
	}
	// The task can be claimed again.
	if _, err := svc.Claim(ctx, service.ClaimOptions{Agent: "claude"}); err != nil {
		t.Errorf("reclaim: %v", err)
	}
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
	if _, err := f.svc.Approve(f.ctx, nil, "me"); err == nil {
		t.Error("no ids should fail")
	}
	todo, inbox := f.task("t", "todo"), f.task("i", "inbox")
	// Approving a todo task is a no-op; requeueing an inbox task is not allowed.
	if _, err := f.svc.Approve(f.ctx, []int64{todo.Number, inbox.Number}, "me"); err != nil {
		t.Error(err)
	}
	_, err := f.svc.Requeue(f.ctx, []int64{f.task("x", "inbox").Number}, "me")
	wantErr(t, "requeue inbox", err, "cannot requeue")
	if n, err := f.svc.MarkSeen(f.ctx, nil, true); n != 0 || err != nil {
		t.Errorf("MarkSeen none: %d %v", n, err)
	}
	if n, err := f.svc.MarkSeen(f.ctx, []int64{todo.Number}, false); n != 1 || err != nil {
		t.Errorf("MarkSeen unread: %d %v", n, err)
	}
}
