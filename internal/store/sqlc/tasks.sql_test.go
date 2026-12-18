package sqlc_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/store"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

func TestTaskQueries(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "fury.db"))
	require.NoError(t, err)
	defer db.Close()
	q := sqlc.New(db)

	now := "2026-12-18T00:00:00Z"
	repo, err := q.UpsertRepository(ctx, sqlc.UpsertRepositoryParams{
		RemoteUrl: "github.com/ktsu2i/blog", Owner: "ktsu2i", Name: "blog", Path: "/tmp/blog", CreatedAt: now,
	})
	require.NoError(t, err)
	again, err := q.UpsertRepository(ctx, sqlc.UpsertRepositoryParams{
		RemoteUrl: "github.com/ktsu2i/blog", Owner: "ktsu2i", Name: "blog", CreatedAt: now,
	})
	require.NoError(t, err)
	require.Equal(t, repo.ID, again.ID, "upsert should keep id and path: %+v", again)
	require.Equal(t, "/tmp/blog", again.Path, "upsert should keep id and path: %+v", again)

	task, err := q.CreateTask(ctx, sqlc.CreateTaskParams{
		RepositoryID: repo.ID, Title: "Fix RSS", Status: "inbox", Priority: "medium", CreatedAt: now, UpdatedAt: now,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), task.ID, "first task id = %d, want 1", task.ID)
	_, err = q.UpdateTaskStatus(ctx, sqlc.UpdateTaskStatusParams{Status: "bogus", UpdatedAt: now, ID: task.ID})
	assert.Error(t, err, "status CHECK constraint should reject unknown status")
	got, err := q.UpdateTaskStatus(ctx, sqlc.UpdateTaskStatusParams{Status: "todo", UpdatedAt: now, ID: task.ID})
	require.NoError(t, err, "update status: %v %+v", err, got)
	require.Equal(t, "todo", got.Status, "update status: %v %+v", err, got)
}
