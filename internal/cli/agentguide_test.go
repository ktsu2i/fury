package cli_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAgentGuide(t *testing.T) {
	e := newTestEnv(t)
	e.mustInit()
	out := e.mustRun("agent-guide")
	for _, want := range []string{"Repository: ktsu2i/blog", "`type:bug` Fix a defect", "high > medium > low", "fury task claim --next"} {
		assert.Contains(t, out, want, "guide")
	}
	_, err := e.runIn(t.TempDir(), "", "agent-guide")
	assert.NoError(t, err, "outside repo")
}

func TestViewForAgent(t *testing.T) {
	e := newTestEnv(t)
	e.mustInit()
	e.mustRun("task", "create", "Fix refresh token", "-s", "todo", "-b", "Tell expired tokens apart", "-l", "type:bug")
	e.mustRun("task", "append", "TASK-1", "check session.ts too")
	e.mustRun("task", "claim", "TASK-1")
	out := e.mustRun("task", "view", "TASK-1", "--for-agent")
	for _, want := range []string{"# Fix refresh token", "Tell expired tokens apart", "check session.ts too", "`fury/TASK-1-fix-refresh-token`", "Task-ID: TASK-1"} {
		assert.Contains(t, out, want, "prompt")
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
		{name: "agent-guide outside with labels", dir: "out", args: []string{"agent-guide"}, out: "`type:bug`"},
		{name: "agent-guide without labels", dir: "out", args: []string{"agent-guide"}, out: "(none defined)", before: noConfig},
		{name: "agent-guide broken", args: []string{"agent-guide"}, err: "bogus", before: brokenConfig},
		{name: "agent-guide no remote", dir: noRemoteRepo(t), args: []string{"agent-guide"}, err: "no git remote"},
	})
}
