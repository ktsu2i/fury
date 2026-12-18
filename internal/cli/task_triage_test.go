package cli

import (
	"strings"
	"testing"
)

func TestTriage(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	for _, title := range []string{"a", "b", "c", "d"} {
		e.mustRun("task", "create", title)
	}
	out := e.mustRun("task", "approve", "TASK-1", "2")
	if !strings.Contains(out, "TASK-1 → todo") || !strings.Contains(out, "TASK-2 → todo") {
		t.Errorf("approve: %s", out)
	}
	e.mustRun("task", "dismiss", "TASK-3", "-m", "works as intended")
	out = e.mustRun("task", "view", "TASK-3")
	if !strings.Contains(out, "dismissed") || !strings.Contains(out, "works as intended") {
		t.Errorf("dismiss: %s", out)
	}
	// Re-approving a dismissed task works.
	e.mustRun("task", "approve", "TASK-3")

	out = e.mustRun("task", "list", "--compact", "--status", "inbox")
	if strings.TrimSpace(out) != "TASK-4 inbox/medium d" {
		t.Errorf("inbox: %q", out)
	}
	// Unknown id in a batch changes nothing.
	if _, err := e.run("task", "approve", "TASK-4", "TASK-99"); err == nil {
		t.Error("expected error")
	}
	out = e.mustRun("task", "list", "--compact", "--status", "inbox")
	if !strings.Contains(out, "TASK-4") {
		t.Error("batch should be atomic")
	}

	out = e.mustRun("task", "list", "--json", "--status", "inbox")
	if !strings.Contains(out, `"unseen": true`) {
		t.Errorf("new task should be unseen: %s", out)
	}
	e.mustRun("task", "seen", "TASK-4")
	out = e.mustRun("task", "list", "--json", "--status", "inbox")
	if !strings.Contains(out, `"unseen": false`) {
		t.Errorf("seen: %s", out)
	}
}
