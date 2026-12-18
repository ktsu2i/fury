package cli_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/ktsu2i/fury/internal/cli"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHelp(t *testing.T) {
	var out bytes.Buffer
	cmd := cli.NewRootCmd(&out, &out)
	cmd.SetArgs([]string{"--help"})
	require.NoError(t, cmd.Execute())
	require.Contains(t, out.String(), "fury init", "help should include examples")
}

func TestMainExitCodes(t *testing.T) {
	t.Setenv("FURY_DB", filepath.Join(t.TempDir(), "fury.db"))
	var out, errOut bytes.Buffer
	code := cli.Main([]string{"--version"}, &out, &errOut)
	assert.Equal(t, 0, code, "--version: %d %s", code, errOut.String())
	errOut.Reset()
	code = cli.Main([]string{"--bogus"}, &out, &errOut)
	require.Equal(t, 1, code, "unknown flag: %d %q", code, errOut.String())
	assert.Contains(t, errOut.String(), "Error:", "unknown flag: %d", code)
	// A command that already reported what happened exits quietly.
	t.Chdir(t.TempDir())
	errOut.Reset()
	code = cli.Main([]string{"task", "claim", "--next"}, &out, &errOut)
	require.Equal(t, cli.ExitNothingToClaim, code, "nothing to claim: %d %q", code, errOut.String())
	assert.NotContains(t, errOut.String(), "Error:", "nothing to claim: %d", code)
}

func TestRootHelp(t *testing.T) {
	runCases(t, []cliCase{
		{name: "root help", args: []string{}, out: "Usage:"},
	})
}
