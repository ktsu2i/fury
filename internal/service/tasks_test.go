package service_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/service"
)

func git(t testing.TB, dir string, args ...string) string {
	t.Helper()
	c := exec.CommandContext(t.Context(), "git", args...)
	c.Dir = dir
	b, err := c.CombinedOutput()
	require.NoError(t, err, string(b))
	return strings.TrimSpace(string(b))
}

func repo(t testing.TB, auto bool) *service.Service {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	git(t, dir, "config", "user.email", "test@example.com")
	git(t, dir, "config", "user.name", "Test")
	s, err := service.Open(dir)
	require.NoError(t, err)
	writeConfig(t, s, fmt.Sprintf("git:\n  auto_commit: %t\n", auto))
	return s
}

func writeConfig(t testing.TB, s *service.Service, text string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(s.Dir, config.FileName), []byte(text), 0600))
}

func create(t testing.TB, s *service.Service, title string) service.Task {
	t.Helper()
	item, err := s.Create(service.CreateTaskInput{Title: title, Body: "## Header\r\n- [ ] keep  \r\n"})
	require.NoError(t, err)
	return item
}

func TestLifecycle(t *testing.T) {
	for _, auto := range []bool{true, false} {
		t.Run(strconv.FormatBool(auto), func(t *testing.T) {
			s := repo(t, auto)
			other := filepath.Join(s.Dir, "other")
			require.NoError(t, os.WriteFile(other, []byte("staged"), 0600))
			git(t, s.Dir, "add", "other")
			a := create(t, s, "One")
			b := create(t, s, "Two")
			require.Equal(t, "TASK-1", a.ID)
			ids := []string{a.ID, b.ID}
			for _, st := range []string{"todo", "in-progress", "in-review", "done"} {
				_, err := s.Edit(service.Edit{IDs: ids, Status: st})
				require.NoError(t, err)
			}
			assert.FileExists(t, filepath.Join(s.Dir, "done", "TASK-2.md"))
			assert.NoFileExists(t, filepath.Join(s.Dir, b.Path()))
			c := create(t, s, "Three")
			assert.Equal(t, "TASK-3", c.ID)
			noted, err := s.Edit(service.Edit{IDs: ids[:1], Note: "auth.ts test"})
			require.NoError(t, err)
			assert.Regexp(t, `^### \d{4}-\d{2}-\d{2} \d{2}:\d{2}\nauth\.ts test\n$`, noted[0].Notes)
			noted, err = s.Edit(service.Edit{IDs: ids[:1], Note: "second", Author: " Ada\n Lovelace "})
			require.NoError(t, err)
			assert.Regexp(t, `\n### [\d: -]+ · Ada Lovelace\nsecond\n$`, noted[0].Notes)
			items, err := s.Edit(service.Edit{IDs: ids, Status: "in-review"})
			require.NoError(t, err)
			require.Len(t, items, 2)
			assert.Equal(t, "in_review", items[0].Status)
			assert.Equal(t, a.Body, items[0].Body)
			assert.Contains(t, items[0].Notes, "auth.ts")
			found, _, err := s.List(service.Filter{Query: "status:in-review missing auth.ts", Any: true, File: "auth.ts"})
			require.NoError(t, err)
			require.Len(t, found, 1)
			assert.Equal(t, "other", git(t, s.Dir, "diff", "--cached", "--name-only"))
			if auto {
				assert.Empty(t, git(t, s.Dir, "diff", "--name-only"))
				assert.Contains(t, git(t, s.Dir, "log", "-1", "--format=%B"), "Fury-Operation: triage")
				assert.NotContains(t, git(t, s.Dir, "ls-tree", "--name-only", "HEAD"), "other")
			}
		})
	}
}

func TestManualChanges(t *testing.T) {
	s := repo(t, true)
	a := create(t, s, "One")
	path := filepath.Join(s.Dir, a.Path())
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	manual := strings.Replace(string(data), "id: ", "# kept\nid: ", 1)
	manual = strings.Replace(manual, "title: One", "title: External # renamed\ncustom: {nested: [1, 2]} # extra", 1)
	require.NoError(t, os.WriteFile(path, []byte(manual), 0600))
	edit := service.Edit{IDs: []string{a.ID}, Status: "dismissed"}
	_, err = s.Edit(edit)
	require.ErrorContains(t, err, "manual")
	git(t, s.Dir, "add", a.Path())
	_, err = s.Edit(edit)
	require.ErrorContains(t, err, "staged")
	git(t, s.Dir, "commit", "-m", "manual")
	updated, err := s.Edit(edit)
	require.NoError(t, err)
	assert.Equal(t, a.Body, updated[0].Body)
	assert.Contains(t, updated[0].Extra, "custom")
	assert.NotContains(t, updated[0].Extra, "title")
	saved, err := os.ReadFile(filepath.Join(s.Dir, updated[0].Path()))
	require.NoError(t, err)
	for _, line := range []string{"# kept\nid: TASK-1\n", "title: External # renamed\n", "custom: {nested: [1, 2]} # extra\n", "status: dismissed\n"} {
		assert.Contains(t, string(saved), line)
	}
	assert.Equal(t, "TASK-2", create(t, s, "next").ID)
	require.NoError(t, os.WriteFile(path, data, 0600))
	_, err = s.Create(service.CreateTaskInput{Title: "no"})
	require.ErrorContains(t, err, "duplicate")
}

func TestConcurrent(t *testing.T) {
	s := repo(t, false)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { _, err := s.Create(service.CreateTaskInput{Title: "Concurrent"}); assert.NoError(t, err) })
	}
	wg.Wait()
	assert.Equal(t, "TASK-11", create(t, s, "Next").ID)
}

func BenchmarkList(b *testing.B) {
	s := repo(b, false)
	a := create(b, s, "benchmark")
	data, err := os.ReadFile(filepath.Join(s.Dir, a.Path()))
	require.NoError(b, err)
	for i := 2; i <= 3000; i++ {
		id := fmt.Sprintf("TASK-%d", i)
		require.NoError(b, os.WriteFile(filepath.Join(s.Dir, "tasks", id+".md"), []byte(strings.Replace(string(data), a.ID, id, 1)), 0600))
	}
	for b.Loop() {
		items, _, err := s.List(service.Filter{Query: "keep"})
		require.NoError(b, err)
		require.Len(b, items, 3000)
	}
}
