package cli_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	l := lines(out)
	require.Len(t, l, 2, "ranking:\n%s", out)
	require.True(t, strings.HasPrefix(l[0], "TASK-1 "), "ranking:\n%s", out)
	assert.True(t, strings.HasPrefix(l[1], "TASK-2 "), "ranking:\n%s", out)
	out = e.mustRun("task", "search", "refresh", "expired", "--compact")
	l = lines(out)
	require.Len(t, l, 1, "AND:\n%s", out)
	assert.True(t, strings.HasPrefix(l[0], "TASK-1 "), "AND:\n%s", out)
	out = e.mustRun("task", "search", "expired", "JST", "--any", "--compact")
	l = lines(out)
	assert.Len(t, l, 2, "OR:\n%s", out)
	// Dismissed tasks are included; a 2-character word matches as a substring.
	out = e.mustRun("task", "search", "JS", "--compact")
	assert.Contains(t, out, "TASK-3 dismissed", "dismissed")
	out = e.mustRun("task", "search", "--file", "src/auth/refresh.ts", "--compact")
	l = lines(out)
	require.Len(t, l, 1, "file:\n%s", out)
	assert.True(t, strings.HasPrefix(l[0], "TASK-1 "), "file:\n%s", out)
	// Notes are indexed.
	out = e.mustRun("task", "search", "login screen", "--compact")
	assert.Contains(t, out, "TASK-2", "notes")
	// Edits re-index.
	e.mustRun("task", "edit", "TASK-3", "--title", "Feed time zone")
	out = e.mustRun("task", "search", "zone", "--compact")
	assert.Contains(t, out, "TASK-3", "reindex")
	_, err := e.run("task", "search")
	assert.Error(t, err, "empty search should fail")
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
