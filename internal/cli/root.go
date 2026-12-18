// Package cli defines fury's command line interface.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// exitError carries an exit code without printing usage.
type exitError struct {
	code  int
	err   error
	quiet bool // the command already printed what happened
}

func (e *exitError) Error() string { return e.err.Error() }
func (e *exitError) Unwrap() error { return e.err }

// NewRootCmd builds the command tree. Tests call it with their own writers.
func NewRootCmd(stdout, stderr io.Writer) *cobra.Command {
	return newRootCmd(newApp(stdout, stderr))
}

func newRootCmd(a *app) *cobra.Command {
	stdout, stderr := a.stdout, a.stderr
	root := &cobra.Command{
		Use:   "fury",
		Short: "Task and PR tracker for AI Agents",
		Long: `fury tracks the tasks AI Agents find and the pull requests they open.

Agents and people both use the CLI; the Web UI (fury browser) is where people
review and decide. Data lives in ~/.fury/fury.db (SQLite).`,
		Example: `  # Start using fury in a repository
  fury init

  # List tasks in the Inbox
  fury task list -q "status:inbox"

  # Open the Web UI
  fury browser`,
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.CompletionOptions.HiddenDefaultCmd = true

	root.AddGroup(
		&cobra.Group{ID: groupSetup, Title: "Setup:"},
		&cobra.Group{ID: groupTask, Title: "Tasks:"},
		&cobra.Group{ID: groupRun, Title: "Runs:"},
		&cobra.Group{ID: groupPR, Title: "Pull Request:"},
	)
	root.PersistentFlags().StringVar(&a.repoFlag, "repo", "", "repository to act on (owner/name); defaults to the one in the current directory")
	root.PersistentPostRun = func(*cobra.Command, []string) { a.close() }

	root.AddCommand(
		newInitCmd(a),
		newAgentGuideCmd(a),
		newBrowserCmd(a),
		newTaskCmd(a),
		newLabelCmd(a),
		newRunCmd(a),
		newPRCmd(a),
	)
	return root
}

const (
	groupSetup = "setup"
	groupTask  = "task"
	groupRun   = "run"
	groupPR    = "pr"
)

// Main runs the CLI with args and returns the process exit code.
func Main(args []string, stdout, stderr io.Writer) int {
	cmd := NewRootCmd(stdout, stderr)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(context.Background())
	if err == nil {
		return 0
	}
	var ee *exitError
	if !errors.As(err, &ee) {
		ee = &exitError{code: 1, err: err}
	}
	if !ee.quiet {
		fmt.Fprintln(stderr, "Error:", ee)
	}
	return ee.code
}
