package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelp(t *testing.T) {
	var out bytes.Buffer
	cmd := NewRootCmd(&out, &out)
	cmd.SetArgs([]string{"--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "fury init") {
		t.Fatalf("help should include examples, got:\n%s", out.String())
	}
}

func TestMainExitCodes(t *testing.T) {
	t.Setenv("FURY_DB", filepath.Join(t.TempDir(), "fury.db"))
	var out, errOut bytes.Buffer
	if code := Main([]string{"--version"}, &out, &errOut); code != 0 {
		t.Errorf("--version: %d %s", code, errOut.String())
	}
	errOut.Reset()
	if code := Main([]string{"--bogus"}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "Error:") {
		t.Errorf("unknown flag: %d %q", code, errOut.String())
	}
	// A command that already reported what happened exits quietly.
	t.Chdir(t.TempDir())
	errOut.Reset()
	if code := Main([]string{"task", "claim", "--next"}, &out, &errOut); code != exitNothingToClaim || strings.Contains(errOut.String(), "Error:") {
		t.Errorf("nothing to claim: %d %q", code, errOut.String())
	}
}

func TestRootHelp(t *testing.T) {
	runCases(t, []cliCase{
		{name: "root help", args: []string{}, out: "Usage:"},
	})
}
