package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ktsu2i/fury/internal/service"
)

func TestTaskViewList(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "低い", "-p", "low")
	e.mustRun("task", "create", "高い", "-p", "high", "-l", "type:bug", "-b", "本文です")
	e.mustRun("task", "create", "やる", "-s", "todo")

	out := e.mustRun("task", "view", "TASK-2")
	for _, want := range []string{"TASK-2  高い", "ktsu2i/blog · inbox · high · type:bug", "本文です"} {
		if !strings.Contains(out, want) {
			t.Errorf("view missing %q:\n%s", want, out)
		}
	}
	md := e.mustRun("task", "view", "2", "--md")
	if !strings.HasPrefix(md, "# TASK-2 高い\n") {
		t.Errorf("md view: %s", md)
	}

	out = e.mustRun("task", "list", "--compact")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "TASK-3 todo/medium やる") {
		t.Errorf("compact list:\n%s", out)
	}
	out = e.mustRun("task", "list", "--sort", "priority", "--status", "inbox", "--json")
	var ts []service.Task
	if err := json.Unmarshal([]byte(out), &ts); err != nil {
		t.Fatal(err)
	}
	if len(ts) != 2 || ts[0].ID != "TASK-2" || ts[1].ID != "TASK-1" {
		t.Errorf("priority sort: %+v", ts)
	}
	out = e.mustRun("task", "list", "--all-repos")
	if !strings.Contains(out, "REPOSITORY") || !strings.Contains(out, "ktsu2i/blog") {
		t.Errorf("all repos list:\n%s", out)
	}
	if _, err := e.run("task", "view", "TASK-99"); err == nil {
		t.Error("missing task should fail")
	}
	if _, err := e.run("task", "list", "--json", "--md"); err == nil {
		t.Error("--json and --md together should fail")
	}
}

func TestTaskListQuery(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Refresh Tokenの検証", "-l", "type:bug")
	e.mustRun("task", "create", "RSSの日付", "-s", "todo")
	e.mustRun("task", "create", "終わったもの")
	e.mustRun("task", "dismiss", "TASK-3")

	out := e.mustRun("task", "list", "-q", "type:bug", "--compact")
	if strings.TrimSpace(out) != "TASK-1 inbox/medium Refresh Tokenの検証 (type:bug)" {
		t.Errorf("label query: %q", out)
	}
	out = e.mustRun("task", "list", "-q", "status:dismissed", "--compact")
	if !strings.Contains(out, "TASK-3") {
		t.Errorf("status query: %q", out)
	}
	out = e.mustRun("task", "list", "-q", "fresh", "--compact")
	if !strings.Contains(out, "TASK-1") || strings.Contains(out, "TASK-2") {
		t.Errorf("text query: %q", out)
	}
	if _, err := e.run("task", "list", "-q", "is:nope"); err == nil {
		t.Error("bad query should fail")
	}
	// Outside a repository, list covers all repositories.
	out, err := e.runIn(t.TempDir(), "", "task", "list", "--compact")
	if err != nil || !strings.Contains(out, "ktsu2i/blog") {
		t.Errorf("outside repo: %v %q", err, out)
	}

	e.mustRun("task", "seen", "-q", "status:inbox")
	out = e.mustRun("task", "list", "-q", "is:unseen", "--compact")
	if strings.Contains(out, "TASK-1") || !strings.Contains(out, "TASK-2") {
		t.Errorf("seen -q: %q", out)
	}
}
