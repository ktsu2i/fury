package cli

import (
	"strings"
	"testing"
)

func TestAgentGuide(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	out := e.mustRun("agent-guide")
	for _, want := range []string{"Repository: ktsu2i/blog", "`type:bug` Fix a defect", "high > medium > low", "fury task claim --next"} {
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
	e.mustRun("task", "create", "Fix refresh token", "-s", "todo", "-b", "Tell expired tokens apart", "-l", "type:bug")
	e.mustRun("task", "append", "TASK-1", "check session.ts too")
	e.mustRun("task", "claim", "TASK-1")
	out := e.mustRun("task", "view", "TASK-1", "--for-agent")
	for _, want := range []string{"# Fix refresh token", "Tell expired tokens apart", "check session.ts too", "`fury/TASK-1-fix-refresh-token`", "Task-ID: TASK-1"} {
		if !strings.Contains(out, want) {
			t.Errorf("prompt missing %q:\n%s", want, out)
		}
	}
}

func TestAgentGuideDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"agent-guide"}},
	})
}

func TestAgentGuideRepositories(t *testing.T) {
	runCases(t, []cliCase{
		{name: "agent-guide outside", dir: "out", args: []string{"agent-guide"}, out: "outside a repository"},
		{name: "agent-guide broken", dir: brokenRepo(t), args: []string{"agent-guide"}, err: "bogus"},
	})
}
