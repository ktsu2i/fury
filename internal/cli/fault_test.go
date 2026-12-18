package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/dbtest"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
)

// seededRepo is a git repository with fury.yaml, shared by the fixtures of a
// test (the commands only read it).
func seededRepo(t *testing.T) *testEnv {
	t.Helper()
	e := newTestEnv(t)
	if err := os.WriteFile(filepath.Join(e.repo, config.FileName), []byte(config.InitTemplate), 0o644); err != nil {
		t.Fatal(err)
	}
	return e
}

// faultEnv puts a seeded fault-injecting database behind the commands:
// TASK-1 inbox (type:bug), TASK-2 todo, TASK-3 claimed with open PR #7, and
// PR #8 not linked to any task.
func faultEnv(t testing.TB, repo *testEnv) (*testEnv, *dbtest.Injector) {
	t.Helper()
	ctx := context.Background()
	db, inj := dbtest.Open(t)
	svc := service.New(db)
	e := &testEnv{t: t, repo: repo.repo, gh: &fakeGitHub{}, svc: svc}
	cfg, err := config.Load(repo.repo)
	if err != nil {
		t.Fatal(err)
	}
	r, err := svc.EnsureRepository(ctx, config.Repo{RemoteURL: "github.com/ktsu2i/blog", Owner: "ktsu2i", Name: "blog", Root: repo.repo}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []service.CreateTaskInput{
		{Title: "A", Labels: []string{"type:bug"}, Body: "- [ ] x\n"},
		{Title: "B", Status: "todo"},
		{Title: "C", Status: "todo"},
	} {
		if _, err := svc.CreateTask(ctx, r, cfg, in, "me"); err != nil {
			t.Fatal(err)
		}
	}
	c, err := svc.Claim(ctx, service.ClaimOptions{TaskID: 3, Agent: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	e.gh.prs = []github.PR{
		{Number: 8, Title: "Other", State: "open", HeadRef: "x", CIState: "success", UpdatedAt: now},
		{Number: 7, Title: "Fix", State: "open", HeadRef: c.Run.Branch, CIState: "success", UpdatedAt: now},
	}
	if _, err := svc.SyncPRs(ctx, e.gh, r.ID, true); err != nil {
		t.Fatal(err)
	}
	return e, inj
}

func TestCommandDatabaseFailures(t *testing.T) {
	repo := seededRepo(t)
	t.Setenv("FURY_ACTOR", "me")
	for _, c := range []struct {
		args  []string
		stdin string
	}{
		{args: []string{"init"}},
		{args: []string{"agent-guide"}},
		{args: []string{"label", "list"}},
		{args: []string{"task", "create", "X", "--label", "type:bug"}},
		{args: []string{"task", "create", "--stdin"}, stdin: `[{"title":"P"},{"title":"Q"}]`},
		{args: []string{"task", "view", "TASK-3"}},
		{args: []string{"task", "list", "-q", "is:open", "--status", "inbox,todo"}},
		{args: []string{"task", "edit", "TASK-1", "--title", "Y", "--add-label", "type:test"}},
		{args: []string{"task", "append", "TASK-1", "note"}},
		{args: []string{"task", "approve", "TASK-1"}},
		{args: []string{"task", "dismiss", "TASK-1", "-m", "no"}},
		{args: []string{"task", "seen", "-q", "status:inbox"}},
		{args: []string{"task", "search", "A"}},
		{args: []string{"task", "claim", "--next"}},
		{args: []string{"task", "claim", "TASK-2"}},
		{args: []string{"run", "update", "TASK-3", "--extend", "1h"}},
		{args: []string{"run", "finish", "TASK-3", "-m", "done"}},
		{args: []string{"run", "release", "TASK-3"}},
		{args: []string{"run", "list"}},
		{args: []string{"pr", "sync"}},
		{args: []string{"pr", "sync", "--all-repos"}},
		{args: []string{"pr", "list"}},
		{args: []string{"pr", "link", "8", "TASK-2"}},
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			dbtest.Exhaust(t, func(tb testing.TB) (*dbtest.Injector, func() error) {
				e, inj := faultEnv(tb, repo)
				return inj, func() error {
					_, err := e.runIn(e.repo, c.stdin, c.args...)
					return err
				}
			})
		})
	}
}
