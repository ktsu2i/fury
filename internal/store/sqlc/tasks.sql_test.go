package sqlc_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/ktsu2i/fury/internal/store"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

func TestTaskQueries(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "fury.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	q := sqlc.New(db)

	now := "2026-12-18T00:00:00Z"
	repo, err := q.UpsertRepository(ctx, sqlc.UpsertRepositoryParams{
		RemoteUrl: "github.com/ktsu2i/blog", Owner: "ktsu2i", Name: "blog", Path: "/tmp/blog", CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	again, err := q.UpsertRepository(ctx, sqlc.UpsertRepositoryParams{
		RemoteUrl: "github.com/ktsu2i/blog", Owner: "ktsu2i", Name: "blog", CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != repo.ID || again.Path != "/tmp/blog" {
		t.Fatalf("upsert should keep id and path: %+v", again)
	}

	task, err := q.CreateTask(ctx, sqlc.CreateTaskParams{
		RepositoryID: repo.ID, Title: "Fix RSS", Status: "inbox", Priority: "medium", CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if task.ID != 1 {
		t.Errorf("first task id = %d, want 1", task.ID)
	}
	if _, err := q.UpdateTaskStatus(ctx, sqlc.UpdateTaskStatusParams{Status: "bogus", UpdatedAt: now, ID: task.ID}); err == nil {
		t.Error("status CHECK constraint should reject unknown status")
	}
	got, err := q.UpdateTaskStatus(ctx, sqlc.UpdateTaskStatusParams{Status: "todo", UpdatedAt: now, ID: task.ID})
	if err != nil || got.Status != "todo" {
		t.Fatalf("update status: %v %+v", err, got)
	}
}
