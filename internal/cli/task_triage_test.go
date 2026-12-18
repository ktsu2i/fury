package cli_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTriage(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	for _, title := range []string{"a", "b", "c", "d"} {
		e.mustRun("task", "create", title)
	}
	out := e.mustRun("task", "approve", "TASK-1", "2")
	require.Contains(t, out, "TASK-1 → todo", "approve")
	assert.Contains(t, out, "TASK-2 → todo", "approve")
	e.mustRun("task", "dismiss", "TASK-3", "-m", "works as intended")
	out = e.mustRun("task", "view", "TASK-3")
	require.Contains(t, out, "dismissed", "dismiss")
	assert.Contains(t, out, "works as intended", "dismiss")
	// Re-approving a dismissed task works.
	e.mustRun("task", "approve", "TASK-3")

	out = e.mustRun("task", "list", "--compact", "--status", "inbox")
	assert.Equal(t, "TASK-4 inbox/medium d", strings.TrimSpace(out), "inbox: %q", out)
	// Unknown id in a batch changes nothing.
	_, err := e.run("task", "approve", "TASK-4", "TASK-99")
	assert.Error(t, err, "expected error")
	out = e.mustRun("task", "list", "--compact", "--status", "inbox")
	assert.Contains(t, out, "TASK-4", "batch should be atomic")

	out = e.mustRun("task", "list", "--json", "--status", "inbox")
	assert.Contains(t, out, `"unseen": true`, "new task should be unseen")
	e.mustRun("task", "seen", "TASK-4")
	out = e.mustRun("task", "list", "--json", "--status", "inbox")
	assert.Contains(t, out, `"unseen": false`, "seen")
}

func TestTriageDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"task", "approve", "TASK-1"}},
		{args: []string{"task", "dismiss", "TASK-1", "-m", "no"}},
		{args: []string{"task", "seen", "-q", "status:inbox"}},
	})
}

func TestTriageCases(t *testing.T) {
	runCases(t, []cliCase{
		{name: "approve json", args: []string{"task", "approve", "TASK-1", "--json"}, out: `"status": "todo"`},
		{name: "approve bad id", args: []string{"task", "approve", "x"}, err: "invalid task id"},
		{name: "dismiss bad id", args: []string{"task", "dismiss", "x"}, err: "invalid task id"},
		{name: "seen nothing", args: []string{"task", "seen"}, err: "pass task ids or -q"},
		{name: "seen bad id", args: []string{"task", "seen", "x"}, err: "invalid task id"},
		{name: "unseen", args: []string{"task", "seen", "TASK-1", "--unseen"}, out: "as unseen"},
	})
}
