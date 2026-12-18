package cli_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/cli"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/dbtest"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
)

// testEnv is an isolated database plus a git repository to run commands in.
type testEnv struct {
	t    testing.TB
	repo string
	hub  string // the directory fury.yaml lives in (a repository for task management)
	gh   *fakeGitHub
	svc  *service.Service // nil: commands open $FURY_DB themselves
}

// fakeGitHub serves a fixed PR list (or fails with err).
type fakeGitHub struct {
	prs   []github.PR
	calls []github.FetchOptions
	err   error
}

func (f *fakeGitHub) FetchPRs(_ context.Context, _, _ string, opts github.FetchOptions) ([]github.PR, string, error) {
	f.calls = append(f.calls, opts)
	out := make([]github.PR, len(f.prs))
	copy(out, f.prs)
	return out, "ktsu2i", f.err
}

func newTestEnv(t testing.TB) *testEnv {
	t.Helper()
	t.Setenv("FURY_DB", filepath.Join(t.TempDir(), "fury.db"))
	repo := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"remote", "add", "origin", "git@github.com:ktsu2i/blog.git"},
	} {
		out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", repo}, args...)...).CombinedOutput()
		require.NoError(t, err, "git %v: %v %s", args, err, out)
	}
	hub, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	return &testEnv{t: t, repo: repo, hub: hub, gh: &fakeGitHub{}}
}

// mustInit runs fury init in the hub, so the repository uses its fury.yaml.
func (e *testEnv) mustInit() string {
	e.t.Helper()
	out, err := e.runIn(e.hub, "", "init")
	require.NoError(e.t, err, "fury init: %v\n%s", err, out)
	return out
}

// run executes fury with args in the test repository.
func (e *testEnv) run(args ...string) (string, error) {
	return e.runIn(e.repo, "", args...)
}

func (e *testEnv) runIn(dir, stdin string, args ...string) (string, error) {
	return e.runWith(dir, strings.NewReader(stdin), args...)
}

func (e *testEnv) runWith(dir string, stdin io.Reader, args ...string) (string, error) {
	var out bytes.Buffer
	cmd, done := cli.NewTestRootCmd(cli.TestApp{Out: &out, Dir: dir, Stdin: stdin, GitHub: e.gh, Service: e.svc})
	cmd.SetArgs(args)
	err := cmd.Execute()
	done()
	return out.String(), err
}

func (e *testEnv) mustRun(args ...string) string {
	e.t.Helper()
	out, err := e.run(args...)
	require.NoError(e.t, err, "fury %v: %v\n%s", args, err, out)
	return out
}

// seededRepo is a git repository and a hub with fury.yaml, shared by the
// fixtures of a test (the commands only read them).
func seededRepo(t *testing.T) *testEnv {
	t.Helper()
	e := newTestEnv(t)
	require.NoError(t, os.WriteFile(filepath.Join(e.hub, config.FileName), []byte(config.InitTemplate), 0o644))
	return e
}

// faultEnv puts a seeded fault-injecting database behind the commands:
// TASK-1 inbox (type:bug), TASK-2 todo, TASK-3 claimed with open PR #7, and
// PR #8 not linked to any task.
func faultEnv(t testing.TB, repo *testEnv) (*testEnv, *dbtest.Injector) {
	t.Helper()
	ctx := t.Context()
	db, inj := dbtest.Open(t)
	svc := service.New(db)
	e := &testEnv{t: t, repo: repo.repo, hub: repo.hub, gh: &fakeGitHub{}, svc: svc}
	require.NoError(t, svc.SetConfigDir(ctx, repo.hub))
	cfg, err := config.Load(repo.hub)
	require.NoError(t, err)
	r, err := svc.EnsureRepository(ctx, config.Repo{RemoteURL: "github.com/ktsu2i/blog", Owner: "ktsu2i", Name: "blog", Root: repo.repo}, cfg)
	require.NoError(t, err)
	for _, in := range []service.CreateTaskInput{
		{Title: "A", Labels: []string{"type:bug"}, Body: "- [ ] x\n"},
		{Title: "B", Status: "todo"},
		{Title: "C", Status: "todo"},
	} {
		_, err := svc.CreateTask(ctx, r, cfg, in, "me")
		require.NoError(t, err)
	}
	c, err := svc.Claim(ctx, service.ClaimOptions{TaskID: 3, Agent: "claude"})
	require.NoError(t, err)
	now := time.Now()
	e.gh.prs = []github.PR{
		{Number: 8, Title: "Other", State: "open", HeadRef: "x", CIState: "success", UpdatedAt: now},
		{Number: 7, Title: "Fix", State: "open", HeadRef: c.Run.Branch, CIState: "success", UpdatedAt: now},
	}
	_, err = svc.SyncPRs(ctx, e.gh, r.ID, true)
	require.NoError(t, err)
	return e, inj
}

// cliCase runs one command against a fresh faultEnv.
type cliCase struct {
	name   string
	dir    string // "" runs in the repository; "out" outside any repository; "hub" in a git repository holding fury.yaml
	args   []string
	stdin  io.Reader
	env    map[string]string
	noSvc  bool // the command opens $FURY_DB itself
	err    string
	out    string
	before func(t *testing.T, e *testEnv)
}

func runCases(t *testing.T, cases []cliCase) {
	t.Helper()
	repo := seededRepo(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			e, _ := faultEnv(t, repo)
			if c.noSvc {
				e.svc = nil
			}
			if c.before != nil {
				c.before(t, e)
			}
			dir := e.repo
			switch c.dir {
			case "":
			case "out":
				dir = t.TempDir()
			case "hub":
				dir = hubRepo(t, e)
			default:
				dir = c.dir
			}
			stdin := c.stdin
			if stdin == nil {
				stdin = strings.NewReader("")
			}
			out, err := e.runWith(dir, stdin, c.args...)
			if c.err == "" {
				require.NoError(t, err, "fury %v\n%s", c.args, out)
			} else {
				require.ErrorContains(t, err, c.err, "fury %v\n%s", c.args, out)
			}
			assert.Contains(t, out, c.out, "fury %v", c.args)
		})
	}
}

// brokenDB is a $FURY_DB that cannot be opened.
func brokenDB(t *testing.T) map[string]string {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	return map[string]string{"FURY_DB": filepath.Join(file, "fury.db")}
}

func TestCommandsWithoutDatabase(t *testing.T) {
	db := brokenDB(t)
	var cases []cliCase
	for _, args := range [][]string{
		{"init"}, {"label", "list"}, {"task", "view", "TASK-1"}, {"task", "list"}, {"task", "claim", "--next"},
		{"task", "edit", "TASK-1", "--title", "x"}, {"task", "append", "TASK-1", "x"}, {"task", "approve", "TASK-1"},
		{"task", "dismiss", "TASK-1"}, {"task", "seen", "TASK-1"}, {"task", "search", "x"}, {"run", "update", "1", "--extend", "1h"},
		{"run", "finish", "1"}, {"run", "list"}, {"pr", "sync"}, {"pr", "list"}, {"browser", "--port", "0", "--no-open"},
	} {
		cases = append(cases, cliCase{name: strings.Join(args, " "), args: args, env: db, noSvc: true, err: "database directory"})
	}
	cases = append(cases, cliCase{
		name: "no home", args: []string{"task", "list"}, noSvc: true, err: "home directory",
		env: map[string]string{"FURY_DB": "", "FURY_HOME": "", "HOME": ""},
	})
	runCases(t, cases)
}

func TestGitHubClientDefault(t *testing.T) {
	assert.NotNil(t, cli.DefaultGitHub(), "no default GitHub client")
}

// dbCase is a command whose database error paths exhaustCommands walks.
type dbCase struct {
	args  []string
	stdin string
}

// exhaustCommands runs each command against faultEnv with dbtest.Exhaust.
func exhaustCommands(t *testing.T, cases []dbCase) {
	t.Helper()
	repo := seededRepo(t)
	t.Setenv("FURY_ACTOR", "me")
	for _, c := range cases {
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

// gitRepo makes a git repository with an optional origin.
func gitRepo(t testing.TB, origin string) string {
	t.Helper()
	dir := t.TempDir()
	cmds := [][]string{{"init", "-q"}}
	if origin != "" {
		cmds = append(cmds, []string{"remote", "add", "origin", origin})
	}
	for _, args := range cmds {
		out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		require.NoError(t, err, "git %v: %v %s", args, err, out)
	}
	return dir
}

func noRemoteRepo(t testing.TB) string { return gitRepo(t, "") }

// hubRepo makes a git repository holding fury.yaml and registers it as the
// configuration, as fury init in a repository for task management does.
func hubRepo(t *testing.T, e *testEnv) string {
	dir, err := filepath.EvalSymlinks(gitRepo(t, "https://github.com/ktsu2i/tasks"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.FileName), []byte(config.InitTemplate), 0o644))
	require.NoError(t, e.svc.SetConfigDir(t.Context(), dir))
	return dir
}

// brokenConfig points the commands at a fury.yaml that does not parse.
func brokenConfig(t *testing.T, e *testEnv) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.FileName), []byte("bogus: 1\n"), 0o644))
	require.NoError(t, e.svc.SetConfigDir(t.Context(), dir))
}

func TestCurrentRepo(t *testing.T) {
	runCases(t, []cliCase{
		{name: "--repo", dir: "out", args: []string{"--repo", "ktsu2i/blog", "label", "list"}, out: "type:bug"},
		{name: "--repo list", dir: "out", args: []string{"--repo", "ktsu2i/blog", "task", "list"}, out: "TASK-1"},
		{name: "--repo unknown", dir: "out", args: []string{"--repo", "nope/nope", "label", "list"}, err: "not found"},
		{name: "outside", dir: "out", args: []string{"task", "create", "x"}, err: "not inside a git repository"},
		{name: "in the hub", dir: "hub", args: []string{"task", "create", "x"}, err: "holds fury.yaml"},
		{name: "list in the hub", dir: "hub", args: []string{"task", "list", "-q", "is:open"}, out: "blog"},
		{name: "no remote", dir: noRemoteRepo(t), args: []string{"label", "list"}, err: "no git remote"},
		{name: "broken fury.yaml", args: []string{"label", "list"}, err: "bogus", before: brokenConfig},
	})
}
