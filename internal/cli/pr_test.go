package cli

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/github"
)

func TestPRSync(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Fix refresh token", "-s", "todo")
	e.mustRun("task", "create", "Trailer task", "-s", "todo")
	e.mustRun("task", "create", "Closed one", "-s", "todo")
	e.mustRun("task", "claim", "TASK-1")

	now := time.Now()
	e.gh.prs = []github.PR{
		{Number: 31, Title: "Fix token", HeadRef: "fury/TASK-1-fix-refresh-token", State: "open", CIState: "pending", Mergeable: "mergeable", UpdatedAt: now},
		{Number: 32, Title: "Other", HeadRef: "feature/x", Body: "Description\n\nTask-ID: TASK-2\n", State: "merged", Mergeable: "unknown", UpdatedAt: now.Add(-time.Minute)},
		{Number: 33, Title: "Nope", HeadRef: "x", CommitMessages: []string{"wip\n\nTask-ID: TASK-3"}, State: "open", Mergeable: "unknown", UpdatedAt: now.Add(-2 * time.Minute)},
		{Number: 34, Title: "Ghost", HeadRef: "fury/TASK-99-ghost", State: "open", UpdatedAt: now},
	}
	out := e.mustRun("pr", "sync")
	for _, want := range []string{"synced 4 pull request(s)", "TASK-1 ← #31", "TASK-1: in-progress → in-review (#31)", "TASK-2: todo → done (#32)", "TASK-3: todo → in-review (#33)"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	out = e.mustRun("task", "view", "TASK-1")
	if !strings.Contains(out, "PR #31 Fix token (open)") || !strings.Contains(out, "finished") && !strings.Contains(out, "running") {
		t.Errorf("view:\n%s", out)
	}

	// Close PR 33 without merging: TASK-3 goes back to todo.
	e.gh.prs = []github.PR{{Number: 33, Title: "Nope", HeadRef: "x", CommitMessages: []string{"Task-ID: TASK-3"}, State: "closed", UpdatedAt: now}}
	out = e.mustRun("pr", "sync")
	if !strings.Contains(out, "TASK-3: in-review → todo (#33)") {
		t.Errorf("closed:\n%s", out)
	}
	if len(e.gh.calls) != 2 || e.gh.calls[1].Since.IsZero() {
		t.Errorf("second sync should be incremental: %+v", e.gh.calls)
	}
	e.mustRun("pr", "sync", "--full")
	if !e.gh.calls[2].Since.IsZero() {
		t.Error("--full should ignore the last sync")
	}

	// Merge PR 31: TASK-1 done and its run finished.
	e.gh.prs = []github.PR{{Number: 31, Title: "Fix token", HeadRef: "fury/TASK-1-fix-refresh-token", State: "merged", UpdatedAt: now}}
	e.mustRun("pr", "sync")
	out = e.mustRun("task", "view", "TASK-1")
	if !strings.Contains(out, "· done ·") || !strings.Contains(out, "Run #1 finished") {
		t.Errorf("merged:\n%s", out)
	}
}

func TestPRListAndLink(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	e.mustRun("task", "create", "Manual", "-s", "todo")
	now := time.Now()
	e.gh.prs = []github.PR{
		{Number: 1, Title: "Ready", HeadRef: "a", State: "open", CIState: "success", ReviewDecision: "approved", Mergeable: "mergeable", UpdatedAt: now},
		{Number: 2, Title: "Review me", HeadRef: "b", State: "open", CIState: "success", Mergeable: "mergeable", UpdatedAt: now},
		{Number: 3, Title: "Broken", HeadRef: "c", State: "open", CIState: "failure", Mergeable: "mergeable", UpdatedAt: now},
		{Number: 4, Title: "Running", HeadRef: "d", State: "open", CIState: "pending", Mergeable: "unknown", UpdatedAt: now},
		{Number: 5, Title: "WIP", HeadRef: "e", State: "open", IsDraft: true, UpdatedAt: now},
		{Number: 6, Title: "Old", HeadRef: "f", State: "merged", UpdatedAt: now},
	}
	e.mustRun("pr", "sync")
	out := e.mustRun("pr", "list")
	order := []string{"Ready to merge", "#1", "Needs my review", "#2", "Needs fixes", "#3", "Waiting for CI", "#4", "Draft", "#5"}
	pos := -1
	for _, w := range order {
		i := strings.Index(out, w)
		if i < pos {
			t.Fatalf("%q out of order:\n%s", w, out)
		}
		pos = i
	}
	if strings.Contains(out, "Old") {
		t.Errorf("merged PRs should be hidden by default:\n%s", out)
	}
	out = e.mustRun("pr", "list", "--needs-fixes", "--compact")
	if strings.TrimSpace(out) != "#3 needs_fixes ci=failure review=- Broken" {
		t.Errorf("filter: %q", out)
	}
	out = e.mustRun("pr", "list", "--group", "merged", "--compact")
	if !strings.Contains(out, "#6 merged") {
		t.Errorf("merged group: %q", out)
	}

	out = e.mustRun("pr", "link", "2", "TASK-1")
	if !strings.Contains(out, "TASK-1: todo → in-review") {
		t.Errorf("link: %s", out)
	}
	out = e.mustRun("pr", "list", "--needs-review", "--compact")
	if !strings.Contains(out, "tasks=TASK-1") {
		t.Errorf("linked tasks: %s", out)
	}
	out = e.mustRun("task", "view", "TASK-1", "--json")
	if !strings.Contains(out, `"group": "needs_my_review"`) {
		t.Errorf("task json group: %s", out)
	}
	e.mustRun("pr", "link", "2", "TASK-1", "--unlink")
	if _, err := e.run("pr", "link", "99", "TASK-1"); err == nil {
		t.Error("unknown PR should fail")
	}
}

func TestPRDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"pr", "sync"}},
		{args: []string{"pr", "sync", "--all-repos"}},
		{args: []string{"pr", "list"}},
		{args: []string{"pr", "link", "8", "TASK-2"}},
	})
}

func TestPRCommandCases(t *testing.T) {
	runCases(t, []cliCase{
		{name: "pr sync json error", args: []string{"pr", "sync", "--json"}, out: "[]", err: "offline", before: func(t *testing.T, e *testEnv) {
			e.gh.err = errors.New("offline")
		}},
		{name: "pr list json", args: []string{"pr", "list", "--json"}, out: `"number": 7`},
		{name: "pr list compact all", args: []string{"pr", "list", "--compact", "-A"}, out: "ktsu2i/blog #7"},
		{name: "pr list md outside", dir: "out", args: []string{"pr", "list", "--md"}, out: "## Needs my review"},
		{name: "pr list text outside", dir: "out", args: []string{"pr", "list"}, out: "ktsu2i/blog#7"},
		{name: "pr list none", args: []string{"pr", "list", "--ready"}, out: "No matching pull requests"},
		{name: "pr list review decision", args: []string{"pr", "list", "--compact"}, out: "review=approved", before: func(t *testing.T, e *testEnv) {
			if _, err := e.svc.DB().Exec(`UPDATE pull_requests SET review_decision = 'approved'`); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "pr list bad group", args: []string{"pr", "list", "--group", "x"}, err: "unknown PR group"},
		{name: "pr link bad number", args: []string{"pr", "link", "x", "TASK-1"}, err: "invalid PR number"},
		{name: "pr link bad task", args: []string{"pr", "link", "7", "x"}, err: "invalid task id"},
		{name: "pr link two tasks", args: []string{"pr", "link", "7", "1,2"}, err: "one task id"},
	})
}
