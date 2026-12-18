package cli_test

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/ktsu2i/fury/internal/cli"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/service"
)

func TestTaskClaim(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Low priority", "-s", "todo", "-p", "low")
	e.mustRun("task", "create", "Fix refresh token", "-s", "todo", "-p", "high")
	e.mustRun("task", "create", "still in inbox")

	out := e.mustRun("task", "claim", "--next", "--agent", "claude", "--json")
	var c service.Claimed
	require.NoError(t, json.Unmarshal([]byte(out), &c), out)
	require.Equal(t, "TASK-2", c.Task.ID, "claim: %+v", c)
	require.Equal(t, "in-progress", c.Task.Status, "claim: %+v", c)
	require.Equal(t, "fury/TASK-2-fix-refresh-token", c.Run.Branch, "claim: %+v", c)
	assert.Equal(t, "running", c.Run.State, "claim: %+v", c)
	out = e.mustRun("task", "view", "TASK-2")
	assert.Contains(t, out, "Run #1 running · claude", "view shows run")

	e.mustRun("task", "claim", "--next")
	out, err := e.run("task", "claim", "--next", "--json")
	var ee *cli.ExitError
	require.ErrorAs(t, err, &ee, "empty queue: %q", out)
	require.Equal(t, cli.ExitNothingToClaim, ee.Code(), "empty queue: %v %q", err, out)
	assert.Equal(t, `{"task":null,"run":null}`, strings.TrimSpace(out), "empty queue: %v %q", err, out)
	_, err = e.run("task", "claim", "TASK-3")
	assert.Error(t, err, "claiming an inbox task should fail")
	_, err = e.run("task", "claim")
	assert.Error(t, err, "claim without id or --next should fail")
}

func TestClaimConcurrent(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	for range 5 {
		e.mustRun("task", "create", "todo", "-s", "todo")
	}
	var mu sync.Mutex
	got := map[string]int{}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			out, err := e.run("task", "claim", "--next", "--json")
			if err != nil {
				return
			}
			var c service.Claimed
			if json.Unmarshal([]byte(out), &c) == nil {
				mu.Lock()
				got[c.Task.ID]++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	assert.Len(t, got, 5, "want 5 distinct claims")
	for id, n := range got {
		assert.Equal(t, 1, n, "%s claimed %d times", id, n)
	}
}

func TestBranchName(t *testing.T) {
	for title, want := range map[string]string{
		"Fix refresh token":     "fury/TASK-1-fix-refresh-token",
		"Refresh Tokenの検証を改善する": "fury/TASK-1-refresh-token", // CJK is dropped
		"日本語だけ":                 "fury/TASK-1",               // no ASCII words
	} {
		got := service.BranchName(1, title)
		assert.Equal(t, want, got, "%q: %s", title, got)
	}
}

func TestTaskClaimDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"task", "claim", "--next"}},
		{args: []string{"task", "claim", "TASK-2"}},
	})
}

func TestTaskClaimCases(t *testing.T) {
	runCases(t, []cliCase{
		{name: "claim bad id", args: []string{"task", "claim", "x"}, err: "invalid task id"},
		{name: "claim md", args: []string{"task", "claim", "TASK-2", "--md"}, out: "- Branch: fury/TASK-2-b"},
	})
}
