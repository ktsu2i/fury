// Package cli defines fury's command line interface.
package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// NewRootCmd builds the command tree. Tests call it with their own writers.
func NewRootCmd(stdout, stderr io.Writer) *cobra.Command {
	return newRootCmd(newApp(stdout, stderr))
}

func newRootCmd(a *app) *cobra.Command {
	stdout, stderr := a.stdout, a.stderr
	root := &cobra.Command{
		Use:   "fury",
		Short: "Manage Markdown tasks and GitHub pull requests",
		Example: `  # Start using fury in a repository
  fury init

  # List tasks in the Inbox
  fury task list -q "status:inbox"

  # Open the Web UI
  fury browser`,
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE:          showHelp,
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.CompletionOptions.HiddenDefaultCmd = true

	root.AddGroup(
		&cobra.Group{ID: groupSetup, Title: "Setup:"},
		&cobra.Group{ID: groupTask, Title: "Tasks:"},
		&cobra.Group{ID: groupPR, Title: "Pull Request:"},
	)
	root.PersistentFlags().StringVar(&a.repoFlag, "repo", "", "repository to act on (owner/name); defaults to the one in the current directory")

	root.AddCommand(
		newInitCmd(a),
		newAgentGuideCmd(a),
		newBrowserCmd(a),
		newTaskCmd(a),
		newLabelCmd(a),
		newDoctorCmd(a),
		newPRCmd(a),
	)
	for _, group := range root.Commands() {
		if group.HasSubCommands() {
			group.Args = cobra.NoArgs
			group.RunE = showHelp
		}
	}
	return root
}

func showHelp(cmd *cobra.Command, _ []string) error { return cmd.Help() }

const (
	groupSetup = "setup"
	groupTask  = "task"

	groupPR = "pr"
)

// Main runs the CLI with args and returns the process exit code.
func Main(args []string, stdout, stderr io.Writer) int {
	cmd := NewRootCmd(stdout, stderr)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(context.Background())
	if err == nil {
		return 0
	}
	fmt.Fprintln(stderr, "Error:", err)
	return 1
}
