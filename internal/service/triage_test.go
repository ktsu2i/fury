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
