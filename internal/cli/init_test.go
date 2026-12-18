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
	out := e.mustInit()
	assert.Contains(t, out, "Every repository now uses this fury.yaml", "unexpected output")
	_, err := os.Stat(filepath.Join(e.hub, "fury.yaml"))
	require.NoError(t, err)
	out = e.mustInit()
	assert.Contains(t, out, "already exists", "second init should keep the file")
	assert.NotContains(t, out, "Moved", "same directory")

	// Listed repositories are registered and can be named with --repo.
	require.NoError(t, os.WriteFile(filepath.Join(e.hub, "fury.yaml"), []byte("repos: [ktsu2i/fury]\n"), 0o644))
	out = e.mustInit()
	assert.Contains(t, out, "Registered ktsu2i/fury", "unexpected output")
	out, err = e.runIn(e.hub, "", "--repo", "fury", "task", "create", "Listed")
	require.NoError(t, err, out)
	// A repository fury runs in is registered without being listed.
	e.mustRun("task", "create", "Unlisted")
	out, err = e.runIn(e.hub, "", "task", "list", "--json")
	require.NoError(t, err, out)
	assert.Contains(t, out, `"repository": "ktsu2i/fury"`)
	assert.Contains(t, out, `"repository": "ktsu2i/blog"`)

	// Running init in the code repository moves the configuration there.
	out = e.mustRun("init")
	assert.Contains(t, out, "Moved the configuration from "+e.hub, "unexpected output")

	require.NoError(t, os.WriteFile(filepath.Join(e.repo, "fury.yaml"), []byte("pr_sync:\n  interval: 1h\n"), 0o644))
	_, err = e.run("init")
	assert.Error(t, err, "invalid fury.yaml should fail")
}

func TestInitDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"init"}},
	})
}

func TestInitErrors(t *testing.T) {
	runCases(t, []cliCase{
		{name: "init broken fury.yaml", args: []string{"init"}, err: "bogus", before: func(t *testing.T, e *testEnv) {
			require.NoError(t, os.WriteFile(filepath.Join(e.repo, config.FileName), []byte("bogus: 1\n"), 0o644))
		}},
		{name: "init in a missing directory", dir: filepath.Join(t.TempDir(), "gone"), args: []string{"init"}, err: "no such file"},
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
