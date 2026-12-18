package service_test

import (
	"testing"

	"github.com/ktsu2i/fury/internal/service"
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
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("empty list: %#v %v", empty, err)
	}
	a := f.task("a", "inbox")
	f.task("b", "inbox")
	got, err := f.svc.ListTasks(f.ctx, service.ListOptions{RepositoryID: f.repo.ID, Query: "repo:k/r", Sort: service.SortUpdated, Limit: 1})
	if err != nil || len(got) != 1 {
		t.Errorf("updated sort with limit: %v %v", got, err)
	}
	if _, err := f.svc.ListTasks(f.ctx, service.ListOptions{Query: "status:"}); err == nil {
		t.Error("an unparsable query should fail")
	}
	if _, err := f.svc.ListTasks(f.ctx, service.ListOptions{Query: "updated:>soon"}); err == nil {
		t.Error("a query that does not compile should fail")
	}
	if _, err := f.svc.ListTasks(f.ctx, service.ListOptions{Where: "t.id = ?", Args: []any{a.Number}}); err != nil {
		t.Error(err)
	}
	if ids, err := service.ParseIDs([]string{"TASK-1, 2"}); err != nil || len(ids) != 2 {
		t.Errorf("ParseIDs: %v %v", ids, err)
	}
	if _, err := service.ParseIDs([]string{"x"}); err == nil {
		t.Error("ParseIDs should reject x")
	}
}
