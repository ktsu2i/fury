package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ktsu2i/fury/internal/config"
)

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

func TestInitDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"init"}},
	})
}

func TestInitErrors(t *testing.T) {
	runCases(t, []cliCase{
		{name: "init without remote", dir: noRemoteRepo(t), args: []string{"init"}, err: "no git remote"},
		{name: "init broken fury.yaml", dir: brokenRepo(t), args: []string{"init"}, err: "bogus"},
		{name: "init unwritable", args: []string{"init", "--force"}, err: "write fury.yaml", before: func(t *testing.T, e *testEnv) {
			dir := t.TempDir()
			for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://github.com/k/x"}} {
				if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
					t.Fatalf("%v %s", err, out)
				}
			}
			if err := os.Mkdir(filepath.Join(dir, config.FileName), 0o755); err != nil {
				t.Fatal(err)
			}
			e.repo = dir
		}},
	})
}
