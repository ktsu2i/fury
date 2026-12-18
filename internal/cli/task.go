package cli

import (
	"os"

	"github.com/spf13/cobra"
)

func newTaskCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "task",
		Short:   "Create, view and triage tasks",
		GroupID: groupTask,
	}
	cmd.AddCommand(
		newTaskCreateCmd(a),
		newTaskViewCmd(a),
		newTaskListCmd(a),
		newTaskEditCmd(a),
		newTaskAppendCmd(a),
		newTaskApproveCmd(a),
		newTaskDismissCmd(a),
		newTaskSeenCmd(a),
		newTaskSearchCmd(a),
		newTaskClaimCmd(a),
	)
	return cmd
}

// actor names who made a change: $FURY_ACTOR (Agents set it), else the OS user.
func actor() string {
	if v := os.Getenv("FURY_ACTOR"); v != "" {
		return v
	}
	if v := os.Getenv("USER"); v != "" {
		return v
	}
	return "human"
}
