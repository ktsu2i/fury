package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/config"
)

func TestInit(t *testing.T) {
	e := newTestEnv(t)
	out := e.mustRun("init")
	assert.Contains(t, out, "Registered ktsu2i/blog", "unexpected output")
	_, err := os.Stat(filepath.Join(e.repo, "fury.yaml"))
	require.NoError(t, err)
	out = e.mustRun("init")
	assert.Contains(t, out, "already exists", "second init should keep the file")
	require.NoError(t, os.WriteFile(filepath.Join(e.repo, "fury.yaml"), []byte("pr_sync:\n  interval: 1h\n"), 0o644))
	_, err = e.run("init")
	assert.Error(t, err, "invalid fury.yaml should fail")
	_, err = e.runIn(t.TempDir(), "", "init")
	assert.Error(t, err, "init outside a repository should fail")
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
				out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
				require.NoError(t, err, "%v %s", err, out)
			}
			require.NoError(t, os.Mkdir(filepath.Join(dir, config.FileName), 0o755))
			e.repo = dir
		}},
	})
}
