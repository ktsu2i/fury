package service_test

import (
	"testing"

	"github.com/ktsu2i/fury/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListDatabaseFailures(t *testing.T) {
	exhaust(t, "ListTasks", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		return f, func() error {
			_, err := f.svc.ListTasks(f.ctx, service.ListOptions{RepositoryID: f.repo.ID, Query: "rich"})
			return err
		}
	})
}

func TestListOptions(t *testing.T) {
	f := newFx(t)
	empty, err := f.svc.ListTasks(f.ctx, service.ListOptions{})
	require.NoError(t, err, "empty list: %#v", empty)
	require.NotNil(t, empty, "empty list: %#v %v", empty, err)
	assert.Len(t, empty, 0, "empty list: %#v %v", empty, err)
	a := f.task("a", "inbox")
	f.task("b", "inbox")
	got, err := f.svc.ListTasks(f.ctx, service.ListOptions{RepositoryID: f.repo.ID, Query: "repo:k/r", Sort: service.SortUpdated, Limit: 1})
	require.NoError(t, err, "updated sort with limit: %v", got)
	assert.Len(t, got, 1, "updated sort with limit: %v %v", got, err)
	_, err = f.svc.ListTasks(f.ctx, service.ListOptions{Query: "status:"})
	assert.Error(t, err, "an unparsable query should fail")
	_, err = f.svc.ListTasks(f.ctx, service.ListOptions{Query: "updated:>soon"})
	assert.Error(t, err, "a query that does not compile should fail")
	_, err = f.svc.ListTasks(f.ctx, service.ListOptions{Where: "t.id = ?", Args: []any{a.Number}})
	assert.NoError(t, err)
	ids, err := service.ParseIDs([]string{"TASK-1, 2"})
	require.NoError(t, err, "ParseIDs: %v", ids)
	assert.Len(t, ids, 2, "ParseIDs: %v %v", ids, err)
	_, err = service.ParseIDs([]string{"x"})
	assert.Error(t, err, "ParseIDs should reject x")
}
