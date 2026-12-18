package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/service"
)

func printTriaged(a *app, f output.Format, ts []service.Task) error {
	if f != output.Text {
		return output.Tasks(a.stdout, f, ts, true)
	}
	for _, t := range ts {
		fmt.Fprintf(a.stdout, "%s → %s\t%s\n", t.ID, t.Status, t.Title)
	}
	return nil
}

func newTaskApproveCmd(a *app) *cobra.Command {
	var format func() output.Format
	cmd := &cobra.Command{
		Use:   "approve <id>...",
		Short: "Approve tasks (move them to todo)",
		Long: `Approves inbox tasks, moving them to todo, where Dispatch claims them.
Several ids may be given; if any of them cannot be approved, nothing changes.
A dismissed task can be approved again.`,
		Example: `  fury task approve TASK-142
  fury task approve TASK-142 TASK-143 TASK-150
  fury task approve 142,143`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := service.ParseIDs(args)
			if err != nil {
				return err
			}
			svc, err := a.service(cmd.Context())
			if err != nil {
				return err
			}
			ts, err := svc.Approve(cmd.Context(), ids, actor())
			if err != nil {
				return err
			}
			return printTriaged(a, format(), ts)
		},
	}
	format = output.Flags(cmd)
	return cmd
}

func newTaskDismissCmd(a *app) *cobra.Command {
	var (
		note   string
		format func() output.Format
	)
	cmd := &cobra.Command{
		Use:   "dismiss <id>...",
		Short: "Dismiss tasks",
		Long: `Dismisses inbox or todo tasks. A reason given with --note is kept in the task's notes.
Dismissed tasks stay searchable, which keeps Scouts from filing them again.`,
		Example: `  fury task dismiss TASK-150
  fury task dismiss TASK-150 TASK-151 --note "works as intended"`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := service.ParseIDs(args)
			if err != nil {
				return err
			}
			svc, err := a.service(cmd.Context())
			if err != nil {
				return err
			}
			ts, err := svc.Dismiss(cmd.Context(), ids, note, actor())
			if err != nil {
				return err
			}
			return printTriaged(a, format(), ts)
		},
	}
	format = output.Flags(cmd)
	cmd.Flags().StringVarP(&note, "note", "m", "", "reason for dismissing (kept in the notes)")
	return cmd
}

func newTaskSeenCmd(a *app) *cobra.Command {
	var (
		unseen bool
		q      string
		all    bool
	)
	cmd := &cobra.Command{
		Use:   "seen [id]...",
		Short: "Mark tasks as seen",
		Long: `Marks tasks as seen; --unseen marks them unseen again.
With -q, every task matching the query is marked (in the current repository, or all with --all-repos).`,
		Example: `  fury task seen TASK-142 TASK-143
  fury task seen -q "status:inbox is:unseen"
  fury task seen TASK-142 --unseen`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if len(args) == 0 && q == "" {
				return errors.New("pass task ids or -q")
			}
			ids, err := service.ParseIDs(args)
			if err != nil {
				return err
			}
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			if q != "" {
				opts := service.ListOptions{Query: q}
				if !all {
					repo, ok, err := a.optionalRepo(ctx)
					if err != nil {
						return err
					}
					if ok {
						opts.RepositoryID = repo.ID
					}
				}
				ts, err := svc.ListTasks(ctx, opts)
				if err != nil {
					return err
				}
				for _, t := range ts {
					ids = append(ids, t.Number)
				}
			}
			n, err := svc.MarkSeen(cmd.Context(), ids, !unseen)
			if err != nil {
				return err
			}
			state := "seen"
			if unseen {
				state = "unseen"
			}
			fmt.Fprintf(a.stdout, "Marked %d task(s) as %s\n", n, state)
			return nil
		},
	}
	cmd.Flags().BoolVar(&unseen, "unseen", false, "mark as unseen instead")
	cmd.Flags().StringVarP(&q, "query", "q", "", "mark every task matching this query")
	cmd.Flags().BoolVarP(&all, "all-repos", "A", false, "apply -q to all repositories")
	return cmd
}
