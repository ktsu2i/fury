package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunLifecycle(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "a", "-s", "todo")
	e.mustRun("task", "create", "b", "-s", "todo")
	e.mustRun("task", "claim", "TASK-1")
	e.mustRun("task", "claim", "TASK-2")

	out := e.mustRun("run", "update", "TASK-1", "--session-url", "https://example.com/s/1", "--extend", "2h", "--json")
	var r service.Run
	require.NoError(t, json.Unmarshal([]byte(out), &r), out)
	require.Equal(t, "https://example.com/s/1", r.SessionURL, "update: %+v", r)
	assert.Equal(t, int64(1), r.ID, "update: %+v", r)
	out = e.mustRun("run", "list", "--active", "--compact")
	assert.Equal(t, 2, strings.Count(out, "\n"), "active runs:\n%s", out)

	// release: task back to todo with a note.
	e.mustRun("run", "release", "2", "-m", "needs a dependency first")
	out = e.mustRun("task", "view", "TASK-2")
	require.Contains(t, out, "· todo ·", "release")
	assert.Contains(t, out, "needs a dependency first", "release")

	// finish without a PR: still in progress, now stalled.
	e.mustRun("run", "finish", "TASK-1")
	out = e.mustRun("task", "list", "-q", "is:stalled", "--compact")
	require.Contains(t, out, "TASK-1", "stalled")
	assert.Contains(t, out, "[stalled]", "stalled")
	_, err := e.run("run", "finish", "TASK-1")
	assert.Error(t, err, "finishing twice should fail")
	out = e.mustRun("run", "list", "--active", "--compact")
	assert.Equal(t, "", strings.TrimSpace(out), "no active runs expected:\n%s", out)
	// Claimed again after release.
	out = e.mustRun("task", "claim", "--next", "--compact")
	assert.True(t, strings.HasPrefix(out, "TASK-2 "), "reclaim: %s", out)
}

func TestRunDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"run", "update", "TASK-3", "--extend", "1h"}},
		{args: []string{"run", "finish", "TASK-3", "-m", "done"}},
		{args: []string{"run", "release", "TASK-3"}},
		{args: []string{"run", "list"}},
	})
}

func TestRunCommandCases(t *testing.T) {
	runCases(t, []cliCase{
		{name: "run update md", args: []string{"run", "update", "TASK-3", "--extend", "1h", "--md"}, out: "run=1 TASK-3"},
		{name: "run update nothing", args: []string{"run", "update", "TASK-3"}, err: "--session-url"},
		{name: "run list json", args: []string{"run", "list", "--json"}, out: `"agent": "claude"`},
		{name: "run list none", args: []string{"run", "list", "--active"}, out: "No Runs", before: func(t *testing.T, e *testEnv) {
			_, err := e.svc.FinishRun(context.Background(), 1, "", "claude")
			require.NoError(t, err)
		}},
		{name: "run list compact expired", args: []string{"run", "list", "--compact"}, out: "[expired]", before: func(t *testing.T, e *testEnv) {
			_, err := e.svc.Claim(context.Background(), service.ClaimOptions{TaskID: 2, Agent: "claude", Lease: time.Nanosecond})
			require.NoError(t, err)
			time.Sleep(time.Millisecond)
		}},
		{name: "run list text expired", args: []string{"run", "list"}, out: "(expired)", before: func(t *testing.T, e *testEnv) {
			_, err := e.svc.Claim(context.Background(), service.ClaimOptions{TaskID: 2, Agent: "claude", Lease: time.Nanosecond})
			require.NoError(t, err)
			time.Sleep(time.Millisecond)
		}},
		{name: "run list finished", args: []string{"run", "list"}, out: "finished", before: func(t *testing.T, e *testEnv) {
			_, err := e.svc.Claim(context.Background(), service.ClaimOptions{TaskID: 2, Agent: "claude", Lease: time.Nanosecond})
			require.NoError(t, err)
			time.Sleep(time.Millisecond)
			_, err = e.svc.FinishRun(context.Background(), 1, "", "claude")
			require.NoError(t, err)
		}},
	})
}
