package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
