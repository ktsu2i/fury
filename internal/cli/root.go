// Package cli defines fury's command line interface.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

// Version is set at build time with -ldflags.
var Version = "dev"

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

// Execute runs the CLI and exits the process with a suitable code.
func Execute() {
	cmd := NewRootCmd(os.Stdout, os.Stderr)
	if err := cmd.ExecuteContext(context.Background()); err != nil {
		var ee *exitError
		if errors.As(err, &ee) {
			if !ee.quiet {
				fmt.Fprintln(os.Stderr, "Error:", err)
			}
			os.Exit(ee.code)
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
