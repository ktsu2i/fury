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
	e.mustRun("task", "create", "元のタイトル", "-l", "type:bug")

	e.mustRun("task", "edit", "TASK-1", "--title", "新しいタイトル", "-p", "high", "--add-label", "type:test")
	out := e.mustRun("task", "view", "TASK-1")
	if !strings.Contains(out, "TASK-1  新しいタイトル") || !strings.Contains(out, "high · type:test") || strings.Contains(out, "type:bug") {
		t.Errorf("edit flags:\n%s", out)
	}
	out = e.mustRun("task", "edit", "TASK-1", "--title", "新しいタイトル")
	if !strings.Contains(out, "変更はありません") {
		t.Errorf("no-op edit: %s", out)
	}
	if _, err := e.run("task", "edit", "TASK-1", "--add-label", "type:nope"); err == nil {
		t.Error("undefined label should fail")
	}
}

func TestTaskEditEditor(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "元", "-b", "古い本文")

	script := filepath.Join(t.TempDir(), "editor.sh")
	content := "#!/bin/sh\ncat > \"$1\" <<'X'\n---\ntitle: エディタで変えた\npriority: low\nlabels: [type:docs]\n---\n新しい本文\nX\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", script)
	e.mustRun("task", "edit", "TASK-1")
	out := e.mustRun("task", "view", "TASK-1")
	for _, want := range []string{"エディタで変えた", "low · type:docs", "新しい本文"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

func TestTaskAppend(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "タスク")
	t.Setenv("FURY_ACTOR", "scout")
	e.mustRun("task", "append", "TASK-1", "別の場所でも起きる")
	if out, err := e.runIn(e.repo, "標準入力から", "task", "append", "TASK-1", "-"); err != nil {
		t.Fatal(err, out)
	}
	out := e.mustRun("task", "view", "TASK-1")
	if !strings.Contains(out, "scout") || !strings.Contains(out, "別の場所でも起きる") || !strings.Contains(out, "標準入力から") {
		t.Errorf("append:\n%s", out)
	}
	if _, err := e.run("task", "append", "TASK-1"); err == nil {
		t.Error("missing note should fail")
	}
}
