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
	e.mustRun("task", "create", "Low", "-p", "low")
	e.mustRun("task", "create", "High", "-p", "high", "-l", "type:bug", "-b", "This is the body")
	e.mustRun("task", "create", "Do it", "-s", "todo")

	out := e.mustRun("task", "view", "TASK-2")
	for _, want := range []string{"TASK-2  High", "ktsu2i/blog · inbox · high · type:bug", "This is the body"} {
		if !strings.Contains(out, want) {
			t.Errorf("view missing %q:\n%s", want, out)
		}
	}
	md := e.mustRun("task", "view", "2", "--md")
	if !strings.HasPrefix(md, "# TASK-2 High\n") {
		t.Errorf("md view: %s", md)
	}

	out = e.mustRun("task", "list", "--compact")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "TASK-3 todo/medium Do it") {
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
	e.mustRun("task", "create", "Validate the refresh token", "-l", "type:bug")
	e.mustRun("task", "create", "RSS dates", "-s", "todo")
	e.mustRun("task", "create", "Finished one")
	e.mustRun("task", "dismiss", "TASK-3")

	out := e.mustRun("task", "list", "-q", "type:bug", "--compact")
	if strings.TrimSpace(out) != "TASK-1 inbox/medium Validate the refresh token (type:bug)" {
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
