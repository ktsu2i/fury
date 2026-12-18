package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ktsu2i/fury/internal/service"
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
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err, out)
	}
	if r.SessionURL != "https://example.com/s/1" || r.ID != 1 {
		t.Errorf("update: %+v", r)
	}
	out = e.mustRun("run", "list", "--active", "--compact")
	if strings.Count(out, "\n") != 2 {
		t.Errorf("active runs:\n%s", out)
	}

	// release: task back to todo with a note.
	e.mustRun("run", "release", "2", "-m", "needs a dependency first")
	out = e.mustRun("task", "view", "TASK-2")
	if !strings.Contains(out, "· todo ·") || !strings.Contains(out, "needs a dependency first") {
		t.Errorf("release:\n%s", out)
	}

	// finish without a PR: still in progress, now stalled.
	e.mustRun("run", "finish", "TASK-1")
	out = e.mustRun("task", "list", "-q", "is:stalled", "--compact")
	if !strings.Contains(out, "TASK-1") || !strings.Contains(out, "[stalled]") {
		t.Errorf("stalled:\n%s", out)
	}
	if _, err := e.run("run", "finish", "TASK-1"); err == nil {
		t.Error("finishing twice should fail")
	}
	out = e.mustRun("run", "list", "--active", "--compact")
	if strings.TrimSpace(out) != "" {
		t.Errorf("no active runs expected:\n%s", out)
	}
	// Claimed again after release.
	out = e.mustRun("task", "claim", "--next", "--compact")
	if !strings.HasPrefix(out, "TASK-2 ") {
		t.Errorf("reclaim: %s", out)
	}
}
