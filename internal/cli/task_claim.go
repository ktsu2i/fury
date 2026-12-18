package cli

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/service"
)

// exitNothingToClaim is the exit code of claim --next when the queue is empty.
const exitNothingToClaim = 2

func newTaskClaimCmd(a *app) *cobra.Command {
	var (
		next       bool
		all        bool
		agent      string
		sessionURL string
		lease      time.Duration
		format     func() output.Format
	)
	cmd := &cobra.Command{
		Use:   "claim [id] --next",
		Short: "Claim a task to work on",
		Long: `Takes a todo task under a lease, creates a Run and moves the task to in-progress.
--next takes the next task by priority, oldest first. Agents claiming at the same time never get the same task.

When there is nothing to claim, the exit code is 2 (with --json: {"task":null,"run":null}).
The lease lasts 1 hour by default; extend it for long work with fury run update <run> --extend.
A task whose lease expired without a PR shows up as Stalled.

Work on the Run's branch (fury/TASK-142-…). A "Task-ID: TASK-142" line in the PR body or a commit links the PR to the task.`,
		Example: `  fury task claim --next --agent claude --json
  fury task claim TASK-142 --agent codex
  fury task claim --next --all-repos --lease 2h`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if next == (len(args) == 1) {
				return errors.New("pass either a task id or --next")
			}
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			opts := service.ClaimOptions{Agent: agent, SessionURL: sessionURL, Lease: lease}
			if len(args) == 1 {
				if opts.TaskID, err = domain.ParseTaskID(args[0]); err != nil {
					return err
				}
			} else if !all {
				repo, ok, err := a.optionalRepo(ctx)
				if err != nil {
					return err
				}
				if ok {
					opts.RepositoryID = repo.ID
				}
			}
			c, err := svc.Claim(ctx, opts)
			if errors.Is(err, service.ErrNothingToClaim) {
				if format() == output.JSON {
					fmt.Fprintln(a.stdout, `{"task":null,"run":null}`)
				} else {
					fmt.Fprintln(a.stderr, "no todo task to claim")
				}
				return &exitError{code: exitNothingToClaim, err: err, quiet: true}
			}
			if err != nil {
				return err
			}
			switch format() {
			case output.JSON:
				return output.WriteJSON(a.stdout, c)
			case output.Compact:
				fmt.Fprintf(a.stdout, "%s run=%d branch=%s lease=%s\n", output.CompactTask(c.Task, true), c.Run.ID, c.Run.Branch, c.Run.LeaseExpiresAt)
				return nil
			case output.MD:
				fmt.Fprint(a.stdout, output.TaskMarkdown(c.Task))
				fmt.Fprintf(a.stdout, "\n- Run: %d\n- Branch: %s\n", c.Run.ID, c.Run.Branch)
				return nil
			}
			fmt.Fprintf(a.stdout, "Claimed %s\t%s\n", c.Task.ID, c.Task.Title)
			fmt.Fprintf(a.stdout, "Run #%d · branch %s · lease until %s\n", c.Run.ID, c.Run.Branch, output.LocalTime(c.Run.LeaseExpiresAt))
			return nil
		},
	}
	format = output.Flags(cmd)
	f := cmd.Flags()
	f.BoolVar(&next, "next", false, "claim the next todo task")
	f.BoolVarP(&all, "all-repos", "A", false, "claim from any repository")
	f.StringVar(&agent, "agent", defaultAgent(), "name of the Agent doing the work (default: $FURY_ACTOR or claude)")
	f.StringVar(&sessionURL, "session-url", "", "URL of the cloud session")
	f.DurationVar(&lease, "lease", service.DefaultLease, "length of the lease")
	return cmd
}

func defaultAgent() string {
	if v := os.Getenv("FURY_ACTOR"); v != "" {
		return v
	}
	return "claude"
}
