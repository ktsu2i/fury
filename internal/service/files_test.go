package service_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/service"
)

func TestInvalidTasks(t *testing.T) {
	s := repo(t, false)
	for _, in := range []service.CreateTaskInput{{}, {Title: "a", Status: "done"}, {Title: "b", Repo: "invalid"}, {Title: "c", Priority: "bad"}, {Title: "d", Labels: []string{"kind:x"}}} {
		_, err := s.Create(in)
		require.ErrorIs(t, err, service.ErrInvalid)
	}
	a := create(t, s, "First")
	for _, e := range []service.Edit{
		{IDs: []string{"1"}, Title: new("")}, {IDs: []string{"1"}, Status: "bad"}, {IDs: []string{"1"}, Priority: "none"}, {IDs: []string{"1"}, Checklist: &service.Checklist{Line: 99}}, {IDs: []string{"x"}}, {IDs: []string{""}}, {}, {IDs: []string{"1", "2"}, Title: new("both")},
	} {
		_, err := s.Edit(e)
		require.ErrorIs(t, err, service.ErrInvalid)
	}
	_, err := s.Edit(service.Edit{IDs: []string{"3"}})
	require.ErrorIs(t, err, service.ErrNotFound)
	_, err = s.Edit(service.Edit{IDs: []string{"1"}, Revisions: map[string]string{"TASK-1": "stale"}})
	require.ErrorIs(t, err, service.ErrConflict)
	_, err = s.Undo()
	require.ErrorIs(t, err, service.ErrConflict)
	_, err = s.Edit(service.Edit{IDs: []string{"1"}, Status: "inbox"})
	require.NoError(t, err)
	dir := filepath.Join(s.Dir, "tasks")
	_, err = service.Open(dir)
	require.Error(t, err)
	for i, body := range []string{"bad", "---\nid: wrong\n---", "---\nid: TASK-4\nstatus: invalid\n---", "---\nid: TASK-5\nstatus: todo\n---"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, fmt.Sprintf("bad%d.md", i)), []byte(body), 0600))
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ignore"), nil, 0600))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "fake.md"), 0700))
	require.NoError(t, os.Rename(filepath.Join(s.Dir, a.Path()), filepath.Join(dir, "wrong.md")))
	items, warnings, err := s.List(service.Filter{})
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, a.ID, items[0].ID)
	assert.Len(t, warnings, 6)
	for _, message := range []string{"expected YAML", "invalid id", "invalid status", "RFC3339", "expected regular", "expected tasks"} {
		assert.Contains(t, strings.Join(warnings, "\n"), message)
	}
	_, err = s.Create(service.CreateTaskInput{Title: "blocked"})
	require.ErrorContains(t, err, "expected YAML")
	assert.NotErrorIs(t, err, service.ErrConflict)
	_, err = s.Edit(service.Edit{IDs: []string{"1"}, Note: "no"})
	require.Error(t, err)
}

func TestMetadataUndo(t *testing.T) {
	s := repo(t, false)
	writeConfig(t, s, config.InitTemplate)
	a := create(t, s, "First")
	path := filepath.Join(s.Dir, a.Path())
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	for i, notes := range []string{"<!-- fury:notes -->", "<!-- fury:notes -->\noriginal"} {
		id := fmt.Sprintf("TASK-%d", i+1)
		text := strings.Replace(string(b), a.ID, id, 1)
		text = strings.Replace(text, "labels: []\n", "", 1)
		require.NoError(t, os.WriteFile(filepath.Join(s.Dir, "tasks", id+".md"), []byte(text+notes), 0600))
	}
	for _, order := range []string{"created", "priority"} {
		rows, _, err := s.List(service.Filter{Sort: order, Limit: 1})
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, "TASK-2", rows[0].ID)
	}
	for _, id := range []string{"1", "2"} {
		_, err = s.Edit(service.Edit{IDs: []string{id}, Note: "new"})
		require.NoError(t, err)
	}
	// A hand-written task may omit labels entirely. Undo must still
	// distinguish restoring an empty list from leaving the field unchanged.
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, []byte(strings.Replace(string(raw), "labels: []\n", "", 1)), 0600))
	edit := service.Edit{IDs: []string{"1"}, Priority: "high", Add: []string{"type:feature"}}
	_, err = s.Edit(edit)
	require.NoError(t, err)
	changed, err := s.Edit(service.Edit{IDs: []string{"1"}, Add: []string{"type:bug"}})
	require.NoError(t, err)
	assert.Equal(t, []string{"type:bug"}, changed[0].Labels)
	restored, err := s.Undo()
	require.NoError(t, err)
	assert.Equal(t, []string{"type:feature"}, restored[0].Labels)
	rows, _, err := s.List(service.Filter{Sort: "priority"})
	require.NoError(t, err)
	assert.Equal(t, "high", rows[0].Priority)
	git(t, s.Dir, "config", "user.email", "someone@example.com")
	_, err = s.Undo()
	require.Error(t, err)
	git(t, s.Dir, "config", "user.email", "test@example.com")
	rows, err = s.Undo()
	require.NoError(t, err)
	assert.Empty(t, rows[0].Labels)
	_, err = s.Edit(edit)
	require.NoError(t, err)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, []byte(strings.Replace(string(data), "priority: high", "priority: low", 1)), 0600))
	_, err = s.Undo()
	require.ErrorContains(t, err, "changed since")
	assert.ErrorIs(t, err, service.ErrConflict)
}

func TestUndoLimit(t *testing.T) {
	s := repo(t, false)
	create(t, s, "First")
	limit := *service.UndoLimit
	*service.UndoLimit = 2
	t.Cleanup(func() { *service.UndoLimit = limit })
	for _, p := range []string{"low", "medium", "high"} {
		_, err := s.Edit(service.Edit{IDs: []string{"1"}, Priority: p})
		require.NoError(t, err)
	}
	for _, want := range []string{"medium", "low"} {
		rows, err := s.Undo()
		require.NoError(t, err)
		assert.Equal(t, want, rows[0].Priority)
	}
	_, err := s.Undo()
	require.ErrorIs(t, err, service.ErrConflict)
}

func TestWorktreesAndClones(t *testing.T) {
	s := repo(t, true)
	create(t, s, "First")
	linked := filepath.Join(t.TempDir(), "linked")
	git(t, s.Dir, "worktree", "add", "--detach", linked)
	clone := filepath.Join(t.TempDir(), "clone")
	git(t, s.Dir, "clone", "--local", s.Dir, clone)
	for _, dir := range []string{s.Dir, linked, clone} {
		other, err := service.Open(dir)
		require.NoError(t, err)
		assert.Equal(t, "TASK-2", create(t, other, "Separate").ID)
	}
	assert.FileExists(t, filepath.Join(s.Dir, ".git", "fury.lock"))
}

func TestFileFailures(t *testing.T) {
	s := repo(t, false)
	input := service.CreateTaskInput{Title: "Create"}
	item := create(t, s, "First")
	path := filepath.Join(s.Dir, item.Path())
	require.Error(t, service.Save(path, []byte("unexpected"), nil))
	require.Error(t, service.Save(path+"/child", nil, nil))
	require.Error(t, service.Save(path+"missing", []byte("lost"), nil))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	largest := "TASK-9223372036854775807"
	require.NoError(t, os.WriteFile(filepath.Join(s.Dir, "tasks", largest+".md"), []byte(strings.Replace(string(data), item.ID, largest, 1)), 0600))
	_, err = s.Create(input)
	require.ErrorContains(t, err, "exhausted")
	_, _, err = s.List(service.Filter{Query: "updated:bad"})
	require.Error(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(s.Dir, "dismissed"), nil, 0600))
	_, _, err = s.List(service.Filter{})
	require.ErrorContains(t, err, "expected directory")
	require.NoError(t, os.Chmod(path, 0))
	defer os.Chmod(path, 0600)
	_, _, err = s.List(service.Filter{})
	require.ErrorIs(t, err, os.ErrPermission)
	dir := filepath.Dir(path)
	require.NoError(t, os.Chmod(dir, 0))
	defer os.Chmod(dir, 0700)
	_, _, err = s.List(service.Filter{})
	require.ErrorIs(t, err, os.ErrPermission)
	require.Error(t, service.Save(path, nil, nil))
	savedDir := s.Dir
	s.Dir = path
	_, _, err = s.List(service.Filter{})
	require.Error(t, err)
	require.Error(t, service.Scan(s))
	s.Dir = savedDir
	require.NoError(t, os.Chmod(s.Dir, 0))
	defer os.Chmod(s.Dir, 0755)
	_, _, err = s.List(service.Filter{})
	require.ErrorIs(t, err, os.ErrPermission)
	require.NoError(t, os.Chmod(s.Dir, 0755))
	lock := filepath.Join(s.Dir, ".git", "fury.lock")
	require.NoError(t, os.Remove(lock))
	require.NoError(t, os.Symlink(filepath.Join(s.Dir, "missing", "lock"), lock))
	_, err = s.Create(input)
	require.Error(t, err)
	_, _, err = s.List(service.Filter{})
	require.Error(t, err)
	_, err = s.Undo()
	require.Error(t, err)
}

func replace[T any](t *testing.T, ptr *T, value T) {
	t.Helper()
	orig := *ptr
	*ptr = value
	t.Cleanup(func() { *ptr = orig })
}

func TestSaveFailures(t *testing.T) {
	s := repo(t, false)
	in := service.CreateTaskInput{Title: "New"}
	create(t, s, "First")
	e := service.Edit{IDs: []string{"1"}, Priority: "high"}
	t.Run("encode", func(t *testing.T) {
		replace(t, service.MarshalHeader, func(any, ...yaml.EncodeOption) ([]byte, error) { return nil, os.ErrInvalid })
		_, err := s.Create(in)
		require.Error(t, err)
		_, err = s.Edit(e)
		require.Error(t, err)
	})
	t.Run("bad header", func(t *testing.T) {
		replace(t, service.MarshalHeader, func(any, ...yaml.EncodeOption) ([]byte, error) { return []byte("invalid\n"), nil })
		_, err := s.Edit(e)
		require.Error(t, err)
	})
	t.Run("write", func(t *testing.T) {
		replace(t, service.WriteTemp, func(*os.File, []byte) (int, error) { return 0, os.ErrPermission })
		_, err := s.Create(in)
		require.ErrorIs(t, err, os.ErrPermission)
	})
	t.Run("concurrent creator", func(t *testing.T) {
		replace(t, service.PublishNew, func(tmp, path string) error {
			if strings.HasSuffix(path, "TASK-2.md") {
				require.NoError(t, os.Link(tmp, path))
			}
			return os.Link(tmp, path)
		})
		assert.Equal(t, "TASK-3", create(t, s, "Third").ID)
	})
	t.Run("journal failure", func(t *testing.T) {
		replace(t, service.PublishNew, func(string, string) error { return os.ErrPermission })
		_, err := s.Edit(e)
		require.ErrorContains(t, err, "undo history failed")
	})
	_, err := s.Edit(service.Edit{IDs: []string{"1"}, Priority: "low"})
	require.NoError(t, err)
	files, err := filepath.Glob(filepath.Join(s.Dir, ".git", "fury-undo-*"))
	require.NoError(t, err)
	require.Len(t, files, 1)
	require.NoError(t, os.WriteFile(files[0], []byte("!"), 0600))
	_, err = s.Undo()
	require.Error(t, err)
	require.NoError(t, os.Remove(files[0]))
	require.NoError(t, os.Mkdir(files[0], 0700))
	_, err = s.Undo()
	require.Error(t, err)
}

func TestRepoIgnoresCase(t *testing.T) {
	s := repo(t, false)
	a, err := s.Create(service.CreateTaskInput{Title: "Scoped", Repo: "acme/app"})
	require.NoError(t, err)
	items, _, err := s.List(service.Filter{Repo: "Acme/App"})
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, a.ID, items[0].ID)
	_, err = s.Edit(service.Edit{IDs: []string{a.ID}, Repo: "ACME/APP", Priority: "low"})
	require.NoError(t, err)
	_, err = s.Edit(service.Edit{IDs: []string{a.ID}, Repo: "acme/other", Priority: "low"})
	require.ErrorIs(t, err, service.ErrNotFound)
}

func TestConfigReload(t *testing.T) {
	s := repo(t, false)
	_, err := s.Create(service.CreateTaskInput{Title: "a", Labels: []string{"area:web"}})
	require.ErrorIs(t, err, service.ErrInvalid)
	writeConfig(t, s, "repos: [a/b]\nlabels:\n  area:\n    values: [web]\n")
	a, err := s.Create(service.CreateTaskInput{Title: "a", Labels: []string{"area:web"}})
	require.NoError(t, err, "fury.yaml applies without reopening")
	got, err := s.PRRepos("")
	require.NoError(t, err)
	assert.Equal(t, repos(t, "a/b"), got)
	writeConfig(t, s, "repos: [\n")
	_, err = s.Config()
	require.Error(t, err)
	_, err = s.Create(service.CreateTaskInput{Title: "b"})
	require.Error(t, err)
	_, err = s.Edit(service.Edit{IDs: []string{a.ID}, Status: "todo"})
	require.Error(t, err)
	_, _, err = s.List(service.Filter{})
	require.Error(t, err)
	_, err = s.PRRepos("")
	require.Error(t, err)
}
