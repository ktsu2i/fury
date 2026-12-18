package cli_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ktsu2i/fury/internal/cli"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaskEditFlags(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Old title", "-l", "type:bug")

	e.mustRun("task", "edit", "TASK-1", "--title", "New title", "-p", "high", "--add-label", "type:test")
	out := e.mustRun("task", "view", "TASK-1")
	require.Contains(t, out, "TASK-1  New title", "edit flags")
	require.Contains(t, out, "high · type:test", "edit flags")
	assert.NotContains(t, out, "type:bug", "edit flags")
	out = e.mustRun("task", "edit", "TASK-1", "--title", "New title")
	assert.Contains(t, out, "nothing changed", "no-op edit")
	_, err := e.run("task", "edit", "TASK-1", "--add-label", "type:nope")
	assert.Error(t, err, "undefined label should fail")
}

func TestTaskEditEditor(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Old", "-b", "old body")

	script := filepath.Join(t.TempDir(), "editor.sh")
	content := "#!/bin/sh\ncat > \"$1\" <<'X'\n---\ntitle: Changed in the editor\npriority: low\nlabels: [type:docs]\n---\nnew body\nX\n"
	require.NoError(t, os.WriteFile(script, []byte(content), 0o755))
	t.Setenv("VISUAL", script)
	e.mustRun("task", "edit", "TASK-1")
	out := e.mustRun("task", "view", "TASK-1")
	for _, want := range []string{"Changed in the editor", "low · type:docs", "new body"} {
		assert.Contains(t, out, want)
	}
}

func TestTaskAppend(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Task")
	t.Setenv("FURY_ACTOR", "scout")
	e.mustRun("task", "append", "TASK-1", "also happens elsewhere")
	out, err := e.runIn(e.repo, "from stdin", "task", "append", "TASK-1", "-")
	require.NoError(t, err, out)
	out = e.mustRun("task", "view", "TASK-1")
	require.Contains(t, out, "scout", "append")
	require.Contains(t, out, "also happens elsewhere", "append")
	assert.Contains(t, out, "from stdin", "append")
	_, err = e.run("task", "append", "TASK-1")
	assert.Error(t, err, "missing note should fail")
}

// fakeEditor writes a script that replaces the edited file with content.
func fakeEditor(t *testing.T, content string) string {
	t.Helper()
	src := filepath.Join(t.TempDir(), "edited.md")
	require.NoError(t, os.WriteFile(src, []byte(content), 0o644))
	return "cp " + src
}

func TestEditor(t *testing.T) {
	// A fake vi for the case where neither $VISUAL nor $EDITOR is set.
	bin := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(bin, "vi"), []byte("#!/bin/sh\nprintf -- '---\\ntitle: From vi\\n---\\n' > \"$1\"\n"), 0o755))
	devNull, err := os.Open(os.DevNull)
	require.NoError(t, err)
	t.Cleanup(func() { _ = devNull.Close() })
	edit := []string{"task", "edit", "TASK-1"}
	editor := func(cmd string) map[string]string { return map[string]string{"VISUAL": "", "EDITOR": cmd} }
	runCases(t, []cliCase{
		{name: "visual", args: edit, env: map[string]string{"VISUAL": fakeEditor(t, "---\ntitle: New\npriority: high\nlabels: [type:test]\n---\nbody\n")}, out: "Updated TASK-1"},
		{name: "no labels", args: append(edit, "--json"), env: editor(fakeEditor(t, "---\ntitle: New\n---\n")), out: `"labels": []`},
		{name: "unchanged", args: edit, env: editor(fakeEditor(t, "---\ntitle: A\nlabels: [type:bug]\n---\n- [ ] x\n")), out: "nothing changed"},
		{name: "vi", args: edit, env: map[string]string{"VISUAL": "", "EDITOR": "", "PATH": bin + ":" + os.Getenv("PATH")}, out: "Updated", stdin: devNull},
		{name: "status", args: edit, env: editor(fakeEditor(t, "---\ntitle: A\nstatus: done\n---\n")), err: "status cannot be changed"},
		{name: "unparsable", args: edit, env: editor(fakeEditor(t, "---\ntitle: A\n")), err: "not closed"},
		{name: "editor fails", args: edit, env: editor("false"), err: `editor "false"`},
		{name: "file removed", args: edit, env: editor("rm"), err: "no such file"},
		{name: "emptied", args: edit, env: editor("cp " + os.DevNull), err: "empty"},
		{name: "no temp dir", args: edit, env: map[string]string{"VISUAL": "true", "TMPDIR": filepath.Join(bin, "missing")}, err: "missing"},
	})

	t.Run("temp file not writable", func(t *testing.T) {
		ro := filepath.Join(t.TempDir(), "ro.md")
		require.NoError(t, os.WriteFile(ro, nil, 0o644))
		*cli.CreateTemp = func(string, string) (*os.File, error) { return os.Open(ro) }
		t.Cleanup(func() { *cli.CreateTemp = os.CreateTemp })
		_, err := cli.EditInEditor(t.Context(), strings.NewReader(""), "x")
		assert.Error(t, err, "a temp file that cannot be written should fail")
	})
}

func TestTaskEditDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"task", "edit", "TASK-1", "--title", "Y", "--add-label", "type:test"}},
		{args: []string{"task", "append", "TASK-1", "note"}},
	})
}

func TestTaskEditInputs(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
		return p
	}
	body := write("body.md", "the body\n")
	missing := filepath.Join(dir, "missing.md")
	fail := iotest.ErrReader(errors.New("read failed"))
	runCases(t, []cliCase{
		{name: "edit bad id", args: []string{"task", "edit", "x"}, err: "invalid task id"},
		{name: "edit body", args: []string{"task", "edit", "TASK-1", "--body", "new", "--json"}, out: `"body": "new"`},
		{name: "edit body file", args: []string{"task", "edit", "TASK-1", "--body-file", body}, out: "Updated TASK-1"},
		{name: "edit body file missing", args: []string{"task", "edit", "TASK-1", "--body-file", missing}, err: "no such file"},
		{name: "append bad id", args: []string{"task", "append", "x", "n"}, err: "invalid task id"},
		{name: "append body file", args: []string{"task", "append", "TASK-1", "--body-file", body}, out: "Appended"},
		{name: "append body file missing", args: []string{"task", "append", "TASK-1", "--body-file", missing}, err: "no such file"},
		{name: "append stdin read", args: []string{"task", "append", "TASK-1", "-"}, stdin: fail, err: "read failed"},
	})
}
