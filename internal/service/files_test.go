package service_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/goccy/go-yaml"
	"github.com/gofrs/flock"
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

func TestMetadata(t *testing.T) {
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
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, []byte(strings.Replace(string(raw), "labels: []\n", "", 1)), 0600))
	_, err = s.Edit(service.Edit{IDs: []string{"1"}, Priority: "high", Add: []string{"type:feature"}})
	require.NoError(t, err)
	changed, err := s.Edit(service.Edit{IDs: []string{"1"}, Add: []string{"type:bug"}})
	require.NoError(t, err)
	assert.Equal(t, []string{"type:bug"}, changed[0].Labels)
	rows, _, err := s.List(service.Filter{Sort: "priority"})
	require.NoError(t, err)
	assert.Equal(t, "high", rows[0].Priority)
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
	_, err = s.Edit(service.Edit{IDs: []string{"1"}, Status: "todo"})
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

func TestGet(t *testing.T) {
	s := repo(t, false)
	first := create(t, s, "First")
	second := create(t, s, "Second")
	_, err := s.Edit(service.Edit{IDs: []string{second.ID}, Status: "done"})
	require.NoError(t, err)
	got, err := s.Get("TASK-2")
	require.NoError(t, err)
	assert.Equal(t, "done", got.Status)
	assert.Contains(t, got.Body, "keep")
	_, err = s.Get("bad")
	require.ErrorIs(t, err, service.ErrInvalid)
	for _, id := range []string{"task-1", "TASK-9"} {
		_, err = s.Get(id)
		require.ErrorIs(t, err, service.ErrNotFound)
	}

	// A file whose name disagrees with its ID is found by the scan.
	data, err := os.ReadFile(filepath.Join(s.Dir, first.Path()))
	require.NoError(t, err)
	require.NoError(t, os.Rename(filepath.Join(s.Dir, first.Path()), filepath.Join(s.Dir, "tasks", "TASK-3.md")))
	got, err = s.Get("TASK-1")
	require.NoError(t, err)
	assert.Equal(t, "First", got.Title)
	_, err = s.Get("TASK-3")
	require.ErrorIs(t, err, service.ErrNotFound)

	link := filepath.Join(s.Dir, "tasks", "TASK-4.md")
	require.NoError(t, os.WriteFile(filepath.Join(s.Dir, "target"), []byte(strings.ReplaceAll(string(data), "TASK-1", "TASK-4")), 0600))
	require.NoError(t, os.Symlink(filepath.Join(s.Dir, "target"), link))
	_, err = s.Get("TASK-4")
	require.ErrorIs(t, err, service.ErrNotFound, "scan skips links")

	path := filepath.Join(s.Dir, "tasks", "TASK-3.md")
	require.NoError(t, os.Chmod(path, 0))
	_, err = s.Get("TASK-3")
	require.ErrorIs(t, err, os.ErrPermission)
	require.NoError(t, os.Chmod(path, 0600))

	require.NoError(t, os.RemoveAll(filepath.Join(s.Dir, "dismissed")))
	require.NoError(t, os.WriteFile(filepath.Join(s.Dir, "dismissed"), nil, 0600))
	_, err = s.Get("TASK-9")
	require.ErrorContains(t, err, "expected directory")

	lock := filepath.Join(s.Dir, ".git", "fury.lock")
	require.NoError(t, os.Remove(lock))
	require.NoError(t, os.Symlink(filepath.Join(s.Dir, "missing", "lock"), lock))
	_, err = s.Get("TASK-2")
	require.Error(t, err)
}

func TestReadsShareLock(t *testing.T) {
	s := repo(t, false)
	create(t, s, "First")
	held := flock.New(filepath.Join(s.Dir, ".git", "fury.lock"))
	require.NoError(t, held.RLock())
	defer held.Unlock()
	done := make(chan error)
	go func() {
		_, _, err := s.List(service.Filter{})
		if err == nil {
			_, err = s.Get("TASK-1")
		}
		done <- err
	}()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		require.FailNow(t, "a read waited for another read")
	}
}

func TestScanReusesParsedFiles(t *testing.T) {
	s := repo(t, false)
	first := create(t, s, "First")
	create(t, s, "Second")
	title := func(id string) string {
		got, err := s.Get(id)
		require.NoError(t, err)
		return got.Title
	}
	list := func() []string {
		items, _, err := s.List(service.Filter{Sort: "created"})
		require.NoError(t, err)
		var titles []string
		for _, t := range items {
			titles = append(titles, t.Title)
		}
		return titles
	}
	assert.Equal(t, []string{"Second", "First"}, list())
	service.Retitle(s, first.Path(), "Cached")
	assert.Equal(t, []string{"Second", "Cached"}, list(), "unchanged bytes are not parsed again")
	_, err := s.Edit(service.Edit{IDs: []string{first.ID}, Title: new("Renamed")})
	require.NoError(t, err)
	assert.Equal(t, []string{"Second", "Renamed"}, list())
	assert.Equal(t, "Renamed", title(first.ID))
	require.NoError(t, os.Remove(filepath.Join(s.Dir, first.Path())))
	list()
	assert.Equal(t, []string{"tasks/TASK-2.md"}, service.Parsed(s))
	// Server requests scan at the same time under the shared lock.
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			items, _, err := s.List(service.Filter{})
			assert.NoError(t, err)
			assert.Len(t, items, 1)
		})
	}
	wg.Wait()
}

func TestScanOpensOnlyChangedFiles(t *testing.T) {
	s := repo(t, false)
	item := create(t, s, "First")
	path := filepath.Join(s.Dir, item.Path())
	replace(t, service.SettleTime, -time.Hour)
	require.NoError(t, service.Scan(s))
	require.NoError(t, os.Chmod(path, 0))
	require.NoError(t, service.Scan(s), "an unchanged file is not opened")
	require.NoError(t, os.Chtimes(path, time.Time{}, time.Now().Add(time.Minute)))
	require.ErrorIs(t, service.Scan(s), os.ErrPermission, "a new modification time reopens the file")

	dir := filepath.Dir(path)
	require.NoError(t, os.Chmod(dir, 0400))
	defer os.Chmod(dir, 0755)
	require.ErrorIs(t, service.Scan(s), os.ErrPermission)
}

func TestScanRereadsRecentFiles(t *testing.T) {
	s := repo(t, false)
	item := create(t, s, "First")
	path := filepath.Join(s.Dir, item.Path())
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.NoError(t, service.Scan(s))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	// The same size, inode and modification time, as a coarse clock leaves them.
	require.NoError(t, os.WriteFile(path, []byte(strings.Replace(string(data), "First", "Other", 1)), 0600))
	require.NoError(t, os.Chtimes(path, info.ModTime(), info.ModTime()))
	items, _, err := s.List(service.Filter{})
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "Other", items[0].Title)
}
