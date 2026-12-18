package cli

import (
	"strings"
	"testing"
)

func TestAgentGuide(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	out := e.mustRun("agent-guide")
	for _, want := range []string{"対象リポジトリ: ktsu2i/blog", "`type:bug` 不具合の修正", "high > medium > low", "fury task claim --next"} {
		if !strings.Contains(out, want) {
			t.Errorf("guide missing %q", want)
		}
	}
	if _, err := e.runIn(t.TempDir(), "", "agent-guide"); err != nil {
		t.Errorf("outside repo: %v", err)
	}
}

func TestViewForAgent(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Fix refresh token", "-s", "todo", "-b", "期限切れを区別する", "-l", "type:bug")
	e.mustRun("task", "append", "TASK-1", "session.ts も確認")
	e.mustRun("task", "claim", "TASK-1")
	out := e.mustRun("task", "view", "TASK-1", "--for-agent")
	for _, want := range []string{"# Fix refresh token", "期限切れを区別する", "session.ts も確認", "`fury/TASK-1-fix-refresh-token`", "Task-ID: TASK-1"} {
		if !strings.Contains(out, want) {
			t.Errorf("prompt missing %q:\n%s", want, out)
		}
	}
}
