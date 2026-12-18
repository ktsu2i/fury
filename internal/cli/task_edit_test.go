package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func TestTaskEditFlags(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Old title", "-l", "type:bug")

	e.mustRun("task", "edit", "TASK-1", "--title", "New title", "-p", "high", "--add-label", "type:test")
	out := e.mustRun("task", "view", "TASK-1")
	if !strings.Contains(out, "TASK-1  New title") || !strings.Contains(out, "high · type:test") || strings.Contains(out, "type:bug") {
		t.Errorf("edit flags:\n%s", out)
	}
	out = e.mustRun("task", "edit", "TASK-1", "--title", "New title")
	if !strings.Contains(out, "nothing changed") {
		t.Errorf("no-op edit: %s", out)
	}
	if _, err := e.run("task", "edit", "TASK-1", "--add-label", "type:nope"); err == nil {
		t.Error("undefined label should fail")
	}
}

func TestTaskEditEditor(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Old", "-b", "old body")

	script := filepath.Join(t.TempDir(), "editor.sh")
	content := "#!/bin/sh\ncat > \"$1\" <<'X'\n---\ntitle: Changed in the editor\npriority: low\nlabels: [type:docs]\n---\nnew body\nX\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", script)
	e.mustRun("task", "edit", "TASK-1")
	out := e.mustRun("task", "view", "TASK-1")
	for _, want := range []string{"Changed in the editor", "low · type:docs", "new body"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

func TestTaskAppend(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Task")
	t.Setenv("FURY_ACTOR", "scout")
	e.mustRun("task", "append", "TASK-1", "also happens elsewhere")
	if out, err := e.runIn(e.repo, "from stdin", "task", "append", "TASK-1", "-"); err != nil {
		t.Fatal(err, out)
	}
	out := e.mustRun("task", "view", "TASK-1")
	if !strings.Contains(out, "scout") || !strings.Contains(out, "also happens elsewhere") || !strings.Contains(out, "from stdin") {
		t.Errorf("append:\n%s", out)
	}
	if _, err := e.run("task", "append", "TASK-1"); err == nil {
		t.Error("missing note should fail")
	}
}

// fakeEditor writes a script that replaces the edited file with content.
func fakeEditor(t *testing.T, content string) string {
	t.Helper()
	src := filepath.Join(t.TempDir(), "edited.md")
	if err := os.WriteFile(src, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return "cp " + src
}

func TestEditor(t *testing.T) {
	// A fake vi for the case where neither $VISUAL nor $EDITOR is set.
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "vi"), []byte("#!/bin/sh\nprintf -- '---\\ntitle: From vi\\n---\\n' > \"$1\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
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
		if err := os.WriteFile(ro, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		createTemp = func(string, string) (*os.File, error) { return os.Open(ro) }
		t.Cleanup(func() { createTemp = os.CreateTemp })
		if _, err := editInEditor(&app{stdin: strings.NewReader("")}, "x"); err == nil {
			t.Error("a temp file that cannot be written should fail")
		}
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
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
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
