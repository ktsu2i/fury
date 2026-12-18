package cli

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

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
	if err := json.Unmarshal([]byte(out), &c); err != nil {
		t.Fatal(err, out)
	}
	if c.Task.ID != "TASK-2" || c.Task.Status != "in-progress" || c.Run.Branch != "fury/TASK-2-fix-refresh-token" || c.Run.State != "running" {
		t.Errorf("claim: %+v", c)
	}
	out = e.mustRun("task", "view", "TASK-2")
	if !strings.Contains(out, "Run #1 running · claude") {
		t.Errorf("view shows run:\n%s", out)
	}

	e.mustRun("task", "claim", "--next")
	out, err := e.run("task", "claim", "--next", "--json")
	var ee *exitError
	if !errors.As(err, &ee) || ee.code != exitNothingToClaim || strings.TrimSpace(out) != `{"task":null,"run":null}` {
		t.Errorf("empty queue: %v %q", err, out)
	}
	if _, err := e.run("task", "claim", "TASK-3"); err == nil {
		t.Error("claiming an inbox task should fail")
	}
	if _, err := e.run("task", "claim"); err == nil {
		t.Error("claim without id or --next should fail")
	}
}

func TestClaimConcurrent(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	for i := 0; i < 5; i++ {
		e.mustRun("task", "create", "todo", "-s", "todo")
	}
	var mu sync.Mutex
	got := map[string]int{}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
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
		}()
	}
	wg.Wait()
	if len(got) != 5 {
		t.Errorf("want 5 distinct claims, got %v", got)
	}
	for id, n := range got {
		if n != 1 {
			t.Errorf("%s claimed %d times", id, n)
		}
	}
}

func TestBranchName(t *testing.T) {
	for title, want := range map[string]string{
		"Fix refresh token":     "fury/TASK-1-fix-refresh-token",
		"Refresh Tokenの検証を改善する": "fury/TASK-1-refresh-token", // CJK is dropped
		"日本語だけ":                 "fury/TASK-1",               // no ASCII words
	} {
		if got := service.BranchName(1, title); got != want {
			t.Errorf("%q: %s, want %s", title, got, want)
		}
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
