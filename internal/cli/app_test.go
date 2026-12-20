package cli_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/cli"
)

func TestCLI(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("FURY_DIR", "")
	dir := filepath.Join(home, "tasks")
	require.NoError(t, exec.CommandContext(t.Context(), "git", "init", "-q", dir).Run())
	t.Chdir(dir)
	legacy := filepath.Join(home, ".fury", "fury.db")
	require.NoError(t, os.MkdirAll(filepath.Dir(legacy), 0700))
	require.NoError(t, os.WriteFile(legacy, []byte("unchanged"), 0600))
	run := func(want int, args ...string) string {
		t.Helper()
		var buf bytes.Buffer
		require.Equal(t, want, cli.Main(args, &buf, &buf), "%v: %s", args, buf.String())
		return buf.String()
	}
	run(1, "doctor")
	run(0, "init")
	run(0, "init")
	guide := run(0, "agent-guide")
	assert.Contains(t, guide, "auto_commit: false")
	assert.Contains(t, guide, "## Query syntax")
	for _, flag := range []string{"--json", "--md", "--compact", "--help"} {
		run(0, "label", "list", flag)
	}
	assert.Contains(t, run(0, "task", "create", "Title", "--label", "type:bug", "--repo", "acme/app", "--json"), "TASK-1")
	assert.Contains(t, run(0, "task", "view", "1", "--repo", "https://github.com/Acme/App.git"), "Title")
	run(0, "task", "edit", "1", "--priority", "low", "--repo", "github.com/acme/app")
	assert.Contains(t, run(1, "task", "view", "1", "--repo", "acme/other"), "task not found")
	run(1, "task", "view", "1", "--repo", "bad")
	run(1, "task", "edit", "1", "--priority", "low", "--repo", "bad")
	require.NoError(t, os.WriteFile("new.md", []byte("---\npriority: high\n---\n# Heading\n- [ ] done"), 0600))
	run(0, "task", "create", "-f", "new.md")
	run(0, "task", "edit", "1", "2", "--status", "todo")
	run(1, "task", "edit", "1", "2", "--title", "no")
	run(0, "task", "edit", "1", "--title", "New", "--body-file", "new.md", "--priority", "high", "--remove-label", "type:bug", "--add-label", "type:docs")
	run(0, "task", "append", "1", "See file.go")
	assert.Contains(t, run(0, "task", "append", "1", "Checked", "--author", "Ada", "--json"), " · Ada\\nChecked")
	run(0, "task", "edit", "1", "--status", "in_progress")
	for _, flag := range []string{"--md", "--compact"} {
		assert.Contains(t, run(0, "task", "list", flag), "in-progress")
	}
	for _, args := range [][]string{{"task", "list"}, {"task", "list", "--all-repos"}, {"task", "view", "1"}} {
		out := run(0, args...)
		assert.Contains(t, out, "in-progress")
		assert.NotContains(t, out, "in_progress")
	}
	assert.Contains(t, run(0, "task", "view", "1", "--json"), `"in_progress"`)
	for _, flag := range []string{"--json", "--md", "--compact"} {
		assert.Contains(t, run(0, "task", "list", "--file", "file.go", "--any", "-q", "no New", "--sort", "priority", "--limit", "1", "--all-repos", flag), "TASK-1")
		assert.Contains(t, run(0, "task", "view", "1", flag), "New")
	}
	assert.Contains(t, run(0, "task", "view", "1"), "See file.go")
	run(0, "task", "edit", "1", "--status", "done")
	assert.NotContains(t, run(0, "task", "list"), "TASK-1")
	assert.Contains(t, run(0, "task", "list", "--status", "done"), "TASK-1")
	assert.Contains(t, run(0, "doctor"), "2 tasks")
	for _, old := range []string{"is:seen", "is:unseen", "is:updated", "is:stalled"} {
		run(1, "task", "list", "-q", old)
	}
	for _, old := range []string{"search", "claim", "approve", "dismiss", "seen"} {
		run(1, "task", old)
	}
	run(1, "run")
	run(1, "sync")
	run(1, "pr", "list")
	run(1, "pr", "sync")
	t.Setenv("FURY_DIR", "~/tasks")
	run(0, "doctor")
	require.NoError(t, os.WriteFile("tasks/broken.md", []byte("---\na: [\n---\n"), 0600))
	assert.Contains(t, run(1, "doctor"), "broken.md")
	for _, args := range [][]string{{"task", "list", "--status", "done"}, {"task", "view", "1"}} {
		out := run(0, args...)
		assert.Contains(t, out, "TASK-1")
		assert.Contains(t, out, "Warning: skipped tasks/broken.md")
	}
	require.NoError(t, os.Chmod("done", 0))
	assert.Contains(t, run(1, "doctor"), "permission denied")
	assert.Contains(t, run(1, "task", "view", "1"), "permission denied")
	require.NoError(t, os.Chmod("done", 0700))
	run(1, "task", "create", "unsafe")
	assert.NoFileExists(t, "tasks/TASK-3.md")
	data, err := os.ReadFile(legacy)
	require.NoError(t, err)
	assert.Equal(t, "unchanged", string(data))
}

func TestInputs(t *testing.T) {
	e := newTestEnv(t)
	t.Setenv("HOME", t.TempDir())
	run := func(ok bool, input string, args ...string) {
		t.Helper()
		out, err := e.runIn("", input, args...)
		if ok {
			require.NoError(t, err, "%v: %s", args, out)
		} else {
			assert.Error(t, err, "%v", args)
		}
	}
	run(true, "", "help")
	run(true, "", "task")
	run(true, "", "label", "list")
	run(true, "", "init")
	run(true, "", "label", "list")
	run(true, "", "task", "list")
	run(true, "# Title\nbody", "task", "create", "--stdin")
	run(true, "note", "task", "append", "1", "--body-file", "-", "--json")
	run(true, `[{"title":"One"},{"title":"Two"}]`, "task", "create", "--stdin", "--json")
	run(true, `{"title":"Another"}`, "task", "create", "--stdin", "--repo", "app/code")
	run(true, "", "task", "list", "--repo", "app/code")
	run(true, "plain", "task", "create", "Plain", "--body-file", "-")
	for _, input := range []string{"[", "[]", "{", "---\nfoo", "---\nfoo: bar\n---\n", "\nno heading"} {
		run(false, input, "task", "create", "--stdin")
	}
	for _, args := range [][]string{
		{"task", "edit", "1"}, {"task", "append", "1"}, {"task", "append", "1", "x", "--body-file", "-"},
		{"task", "view", "invalid"}, {"task", "view", "99"}, {"task", "create", "x", "--stdin"},
		{"task", "edit", "1", "--body-file", "missing"}, {"task", "create", "--file", "missing"},
		{"task", "create", "--body-file", "missing"}, {"task", "list", "--repo", "a/b", "--all-repos"},
		{"task", "list", "--sort", "bad"}, {"label", "list", "--repo", "bad"},
		{"task", "create", "x", "--repo", "bad"},
	} {
		run(false, "", args...)
	}
	t.Setenv("FURY_DIR", t.TempDir())
	for _, args := range [][]string{{"task", "edit", "1"}, {"task", "list"}, {"task", "view", "1"}, {"agent-guide"}, {"label", "list"}, {"init"}} {
		run(false, "", args...)
	}
}

func TestConfigPaths(t *testing.T) {
	e := newTestEnv(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	fail := func(args ...string) { t.Helper(); _, err := e.runIn("", "", args...); require.Error(t, err) }
	t.Setenv("FURY_DIR", "")
	path := filepath.Join(home, ".config", "fury", "config.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
	for _, bad := range []string{"", "remote: example"} {
		require.NoError(t, os.WriteFile(path, []byte(bad), 0600))
		fail("doctor")
	}
	t.Setenv("HOME", "")
	fail("doctor")
	t.Setenv("FURY_DIR", "~/tasks")
	fail("init")
	t.Setenv("FURY_DIR", e.repo)
	fail("init")
	t.Setenv("HOME", path)
	fail("init")
	t.Setenv("HOME", home)
	require.NoError(t, os.Remove(path))
	require.NoError(t, os.Mkdir(path, 0700))
	fail("init")
	require.NoError(t, os.WriteFile("tasks/bad.md", nil, 0600))
	fail("task", "view", "1")
	read := *cli.ReadGuideConfig
	*cli.ReadGuideConfig = func(string) ([]byte, error) { return nil, os.ErrPermission }
	fail("agent-guide")
	*cli.ReadGuideConfig = read
	require.NoError(t, os.WriteFile("fury.yaml", []byte("bad: true"), 0600))
	fail("init")
	require.NoError(t, os.Remove("fury.yaml"))
	orig := *cli.WriteTemplate
	defer func() { *cli.WriteTemplate = orig }()
	*cli.WriteTemplate = func(*os.File, string) (int, error) { return 0, os.ErrPermission }
	fail("init")
	require.NoError(t, os.Remove("fury.yaml"))
	require.NoError(t, os.Chmod(e.repo, 0555))
	defer os.Chmod(e.repo, 0755)
	fail("init")
	require.NoError(t, os.Chmod(e.repo, 0755))
	require.NoError(t, os.Rename("done", "old"))
	require.NoError(t, os.WriteFile("done", nil, 0600))
	fail("init")
	code := t.TempDir()
	require.NoError(t, exec.CommandContext(t.Context(), "git", "init", "-q", code).Run())
	t.Chdir(code)
	require.NoError(t, exec.CommandContext(t.Context(), "git", "remote", "add", "origin", "https://github.com/org/repo").Run())
	_, err := e.runIn("", "", "label", "list")
	require.NoError(t, err)
}
