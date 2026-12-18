package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
)

// testEnv is an isolated database plus a git repository to run commands in.
type testEnv struct {
	t    testing.TB
	repo string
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
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	return &testEnv{t: t, repo: repo, gh: &fakeGitHub{}}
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
	a := newApp(&out, &out)
	a.dir = dir
	a.stdin = stdin
	a.gh = e.gh
	a.svc = e.svc
	cmd := newRootCmd(a)
	cmd.SetArgs(args)
	err := cmd.Execute()
	a.close()
	return out.String(), err
}

func (e *testEnv) mustRun(args ...string) string {
	e.t.Helper()
	out, err := e.run(args...)
	if err != nil {
		e.t.Fatalf("fury %v: %v\n%s", args, err, out)
	}
	return out
}

func TestInit(t *testing.T) {
	e := newTestEnv(t)
	out := e.mustRun("init")
	if !strings.Contains(out, "Registered ktsu2i/blog") {
		t.Errorf("unexpected output: %s", out)
	}
	if _, err := os.Stat(filepath.Join(e.repo, "fury.yaml")); err != nil {
		t.Fatal(err)
	}
	out = e.mustRun("init")
	if !strings.Contains(out, "already exists") {
		t.Errorf("second init should keep the file: %s", out)
	}
	if err := os.WriteFile(filepath.Join(e.repo, "fury.yaml"), []byte("pr_sync:\n  interval: 1h\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := e.run("init"); err == nil {
		t.Error("invalid fury.yaml should fail")
	}
	if _, err := e.runIn(t.TempDir(), "", "init"); err == nil {
		t.Error("init outside a repository should fail")
	}
}
