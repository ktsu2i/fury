package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/service"
)

func TestTaskViewList(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Low", "-p", "low")
	e.mustRun("task", "create", "High", "-p", "high", "-l", "type:bug", "-b", "This is the body")
	e.mustRun("task", "create", "Do it", "-s", "todo")

	out := e.mustRun("task", "view", "TASK-2")
	for _, want := range []string{"TASK-2  High", "ktsu2i/blog · inbox · high · type:bug", "This is the body"} {
		assert.Contains(t, out, want, "view missing %q", want)
	}
	md := e.mustRun("task", "view", "2", "--md")
	assert.True(t, strings.HasPrefix(md, "# TASK-2 High\n"), "md view: %s", md)

	out = e.mustRun("task", "list", "--compact")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	require.Len(t, lines, 3, "compact list:\n%s", out)
	assert.True(t, strings.HasPrefix(lines[0], "TASK-3 todo/medium Do it"), "compact list:\n%s", out)
	out = e.mustRun("task", "list", "--sort", "priority", "--status", "inbox", "--json")
	var ts []service.Task
	require.NoError(t, json.Unmarshal([]byte(out), &ts))
	require.Len(t, ts, 2, "priority sort")
	require.Equal(t, "TASK-2", ts[0].ID, "priority sort: %+v", ts)
	assert.Equal(t, "TASK-1", ts[1].ID, "priority sort: %+v", ts)
	out = e.mustRun("task", "list", "--all-repos")
	require.Contains(t, out, "REPOSITORY", "all repos list")
	assert.Contains(t, out, "ktsu2i/blog", "all repos list")
	_, err := e.run("task", "view", "TASK-99")
	assert.Error(t, err, "missing task should fail")
	_, err = e.run("task", "list", "--json", "--md")
	assert.Error(t, err, "--json and --md together should fail")
}

func TestTaskListQuery(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Validate the refresh token", "-l", "type:bug")
	e.mustRun("task", "create", "RSS dates", "-s", "todo")
	e.mustRun("task", "create", "Finished one")
	e.mustRun("task", "dismiss", "TASK-3")

	out := e.mustRun("task", "list", "-q", "type:bug", "--compact")
	assert.Equal(t, "TASK-1 inbox/medium Validate the refresh token (type:bug)", strings.TrimSpace(out), "label query: %q", out)
	out = e.mustRun("task", "list", "-q", "status:dismissed", "--compact")
	assert.Contains(t, out, "TASK-3", "status query")
	out = e.mustRun("task", "list", "-q", "fresh", "--compact")
	require.Contains(t, out, "TASK-1", "text query")
	assert.NotContains(t, out, "TASK-2", "text query")
	_, err := e.run("task", "list", "-q", "is:nope")
	assert.Error(t, err, "bad query should fail")
	// Outside a repository, list covers all repositories.
	out, err = e.runIn(t.TempDir(), "", "task", "list", "--compact")
	require.NoError(t, err, "outside repo: %v %q", err, out)
	assert.Contains(t, out, "ktsu2i/blog", "outside repo: %v", err)

	e.mustRun("task", "seen", "-q", "status:inbox")
	out = e.mustRun("task", "list", "-q", "is:unseen", "--compact")
	require.NotContains(t, out, "TASK-1", "seen -q")
	assert.Contains(t, out, "TASK-2", "seen -q")
}

func TestTaskViewDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"task", "view", "TASK-3"}},
		{args: []string{"task", "list", "-q", "is:open", "--status", "inbox,todo"}},
	})
}

func TestTaskViewCases(t *testing.T) {
	runCases(t, []cliCase{
		{name: "view bad id", args: []string{"task", "view", "x"}, err: "invalid task id"},
		{name: "list bad sort", args: []string{"task", "list", "--sort", "x"}, err: "unknown --sort"},
		{name: "list bad status", args: []string{"task", "list", "--status", "x"}, err: "unknown status"},
	})
}
