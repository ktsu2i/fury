package cli

import (
	"errors"
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/service"
)

func newRunCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "run",
		Short:   "Record an Agent's work (Runs)",
		Long:    `Updates Runs created by claim. <run> is a Run number, or a task id (TASK-142) for that task's active Run.`,
		GroupID: groupRun,
	}
	cmd.AddCommand(newRunUpdateCmd(a), newRunEndCmd(a, "finish"), newRunEndCmd(a, "release"), newRunListCmd(a))
	return cmd
}

func printRun(a *app, f output.Format, r service.Run) error {
	switch f {
	case output.JSON:
		return output.WriteJSON(a.stdout, r)
	case output.Compact, output.MD:
		fmt.Fprintf(a.stdout, "run=%d %s %s %s lease=%s\n", r.ID, r.TaskID, r.State, r.Branch, r.LeaseExpiresAt)
		return nil
	}
	fmt.Fprintf(a.stdout, "Run #%d (%s) %s · lease until %s\n", r.ID, r.TaskID, r.State, output.LocalTime(r.LeaseExpiresAt))
	return nil
}

func newRunUpdateCmd(a *app) *cobra.Command {
	var (
		sessionURL string
		extend     time.Duration
		format     func() output.Format
	)
	cmd := &cobra.Command{
		Use:   "update <run>",
		Short: "Record the session URL and extend the lease",
		Example: `  fury run update TASK-142 --session-url https://claude.ai/code/session_abc
  fury run update 12 --extend 1h`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			r, err := svc.ResolveRun(ctx, args[0])
			if err != nil {
				return err
			}
			in := service.UpdateRunInput{Extend: extend}
			if cmd.Flags().Changed("session-url") {
				in.SessionURL = &sessionURL
			}
			if in.SessionURL == nil && in.Extend <= 0 {
				return errors.New("pass --session-url and/or --extend")
			}
			r, err = svc.UpdateRun(ctx, r.ID, in)
			if err != nil {
				return err
			}
			return printRun(a, format(), r)
		},
	}
	format = output.Flags(cmd)
	cmd.Flags().StringVar(&sessionURL, "session-url", "", "URL of the cloud session")
	cmd.Flags().DurationVar(&extend, "extend", 0, "extend the lease to this long from now (e.g. 1h)")
	return cmd
}

func newRunEndCmd(a *app, kind string) *cobra.Command {
	var (
		note   string
		format func() output.Format
	)
	cmd := &cobra.Command{Args: cobra.ExactArgs(1)}
	if kind == "finish" {
		cmd.Use = "finish <run>"
		cmd.Short = "Mark a Run finished"
		cmd.Long = `Marks a Run finished. The task stays in progress until its PR is found; without a PR it shows as Stalled.
Put a "Task-ID: TASK-142" line in the PR body or a commit.`
		cmd.Example = `  fury run finish TASK-142
  fury run finish 12 --note "opened PR #31"`
	} else {
		cmd.Use = "release <run>"
		cmd.Short = "Give up a Run and return the task to todo"
		cmd.Long = "Gives up the task when the work cannot go on. The task returns to todo for the next claim. Leave the reason with --note."
		cmd.Example = `  fury run release TASK-142 --note "needs a dependency upgrade first"`
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		svc, err := a.service(ctx)
		if err != nil {
			return err
		}
		r, err := svc.ResolveRun(ctx, args[0])
		if err != nil {
			return err
		}
		if kind == "finish" {
			r, err = svc.FinishRun(ctx, r.ID, note, actor())
		} else {
			r, err = svc.ReleaseRun(ctx, r.ID, note, actor())
		}
		if err != nil {
			return err
		}
		return printRun(a, format(), r)
	}
	format = output.Flags(cmd)
	cmd.Flags().StringVarP(&note, "note", "m", "", "note to add to the task")
	return cmd
}

func newRunListCmd(a *app) *cobra.Command {
	var (
		active bool
		all    bool
		limit  int
		format func() output.Format
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List Runs",
		Example: `  fury run list --active
  fury run list --all-repos --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			var repoID int64
			if !all {
				repo, ok, err := a.optionalRepo(ctx)
				if err != nil {
					return err
				}
				if ok {
					repoID = repo.ID
				}
			}
			runs, err := svc.ListRuns(ctx, active, repoID, limit)
			if err != nil {
				return err
			}
			switch format() {
			case output.JSON:
				return output.WriteJSON(a.stdout, runs)
			case output.Compact, output.MD:
				for _, r := range runs {
					exp := ""
					if r.Expired {
						exp = " [expired]"
					}
					fmt.Fprintf(a.stdout, "run=%d %s %s %s %s%s %s\n", r.ID, r.TaskID, r.State, r.Agent, r.Branch, exp, r.TaskTitle)
				}
				return nil
			}
			if len(runs) == 0 {
				fmt.Fprintln(a.stdout, "No Runs")
				return nil
			}
			tw := tabwriter.NewWriter(a.stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "RUN\tTASK\tSTATE\tAGENT\tLEASE\tTITLE")
			for _, r := range runs {
				lease := output.LocalTime(r.LeaseExpiresAt)
				if r.Expired {
					lease += " (expired)"
				}
				if r.State != "running" {
					lease = "-"
				}
				fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\n", r.ID, r.TaskID, r.State, r.Agent, lease, r.TaskTitle)
			}
			return tw.Flush()
		},
	}
	format = output.Flags(cmd)
	cmd.Flags().BoolVar(&active, "active", false, "only running Runs")
	cmd.Flags().BoolVarP(&all, "all-repos", "A", false, "list all repositories")
	cmd.Flags().IntVarP(&limit, "limit", "n", 50, "maximum number of Runs (0 = no limit)")
	return cmd
}
