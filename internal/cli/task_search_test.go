package cli

import (
	"strings"
	"testing"
)

func TestTaskSearch(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Improve refresh token validation", "-b", "src/auth/refresh.ts returns the same error for expired and invalid tokens")
	e.mustRun("task", "create", "Extend the token lifetime", "-b", "the refresh interval")
	e.mustRun("task", "create", "Show RSS dates in JST")
	e.mustRun("task", "dismiss", "TASK-3")
	e.mustRun("task", "append", "TASK-2", "also on the login screen")

	lines := func(out string) []string { return strings.Split(strings.TrimSpace(out), "\n") }

	// Title match ranks above body match.
	out := e.mustRun("task", "search", "refresh", "--compact")
	if l := lines(out); len(l) != 2 || !strings.HasPrefix(l[0], "TASK-1 ") || !strings.HasPrefix(l[1], "TASK-2 ") {
		t.Errorf("ranking:\n%s", out)
	}
	out = e.mustRun("task", "search", "refresh", "expired", "--compact")
	if l := lines(out); len(l) != 1 || !strings.HasPrefix(l[0], "TASK-1 ") {
		t.Errorf("AND:\n%s", out)
	}
	out = e.mustRun("task", "search", "expired", "JST", "--any", "--compact")
	if l := lines(out); len(l) != 2 {
		t.Errorf("OR:\n%s", out)
	}
	// Dismissed tasks are included; a 2-character word matches as a substring.
	out = e.mustRun("task", "search", "JS", "--compact")
	if !strings.Contains(out, "TASK-3 dismissed") {
		t.Errorf("dismissed:\n%s", out)
	}
	out = e.mustRun("task", "search", "--file", "src/auth/refresh.ts", "--compact")
	if l := lines(out); len(l) != 1 || !strings.HasPrefix(l[0], "TASK-1 ") {
		t.Errorf("file:\n%s", out)
	}
	// Notes are indexed.
	out = e.mustRun("task", "search", "login screen", "--compact")
	if !strings.Contains(out, "TASK-2") {
		t.Errorf("notes:\n%s", out)
	}
	// Edits re-index.
	e.mustRun("task", "edit", "TASK-3", "--title", "Feed time zone")
	out = e.mustRun("task", "search", "zone", "--compact")
	if !strings.Contains(out, "TASK-3") {
		t.Errorf("reindex:\n%s", out)
	}
	if _, err := e.run("task", "search"); err == nil {
		t.Error("empty search should fail")
	}
}

func TestTaskSearchDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"task", "search", "A"}},
	})
}

func TestTaskSearchCases(t *testing.T) {
	runCases(t, []cliCase{
		{name: "search outside", dir: "out", args: []string{"task", "search", "A"}, out: "ktsu2i/blog"},
	})
}
