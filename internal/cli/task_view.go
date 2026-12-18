package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/agentguide"
	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/service"
)

func newTaskViewCmd(a *app) *cobra.Command {
	var (
		format   func() output.Format
		forAgent bool
	)
	cmd := &cobra.Command{
		Use:   "view <id>",
		Short: "Show one task in full",
		Long: `Shows a task's body, notes, labels and its linked Run and PRs. Task ids are unique
across repositories, so this works from anywhere.
--for-agent prints the prompt for a cloud session: the task, the branch to use and
the Task-ID line to put in the PR.`,
		Example: `  fury task view TASK-142
  fury task view TASK-142 --for-agent
  fury task view 142 --json
  fury task view TASK-142 --md`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := domain.ParseTaskID(args[0])
			if err != nil {
				return err
			}
			svc, err := a.service(cmd.Context())
			if err != nil {
				return err
			}
			t, err := svc.GetTask(cmd.Context(), id)
			if err != nil {
				return err
			}
			if forAgent {
				fmt.Fprint(a.stdout, agentguide.Prompt(t))
				return nil
			}
			return output.Task(a.stdout, format(), t)
		},
	}
	format = output.Flags(cmd)
	cmd.Flags().BoolVar(&forAgent, "for-agent", false, "print the prompt for a cloud session")
	return cmd
}

func newTaskListCmd(a *app) *cobra.Command {
	var (
		format   func() output.Format
		q        string
		all      bool
		statuses []string
		sort     string
		limit    int
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List tasks",
		Long: `Lists tasks of the current repository, newest first, leaving out done and dismissed
ones. Outside a repository it lists all repositories.

-q takes a query. Terms are ANDed; a leading - negates a term.
  repo:blog  repo:owner/name        repository (lifts the current-repository limit)
  status:inbox  status:todo,in-progress
  priority:high
  type:bug  area:auth               any other key:value is a label
  created:today  created:yesterday  created:7d  created:>2026-12-01
  created:2026-12-01..2026-12-10  updated:<3d
  is:unseen  is:seen  is:updated  is:open  is:closed  is:stalled
  id:TASK-142
  sort:created  sort:updated  sort:priority
  refresh  "refresh token"          other words: full-text search of title, body and notes
Done and dismissed tasks appear only with status:, is:open or is:closed.

--sort priority is the order claim takes tasks in: highest priority first, then oldest.`,
		Example: `  fury task list
  fury task list -q "status:inbox is:unseen" --compact
  fury task list -q "type:bug -area:auth created:7d"
  fury task list --status inbox --compact
  fury task list --all-repos --json
  fury task list --status done --limit 20`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			opts := service.ListOptions{Query: q, Sort: service.Sort(sort), Limit: limit}
			switch opts.Sort {
			case "", service.SortCreated, service.SortUpdated, service.SortPriority:
			default:
				return fmt.Errorf("unknown --sort %q (want created, updated or priority)", sort)
			}
			if !all {
				repo, ok, err := a.optionalRepo(ctx)
				if err != nil {
					return err
				}
				if ok {
					opts.RepositoryID = repo.ID
				} else {
					all = true
				}
			}
			if len(statuses) > 0 {
				ph := ""
				for i, s := range statuses {
					st, err := domain.ParseStatus(s)
					if err != nil {
						return err
					}
					if i > 0 {
						ph += ","
					}
					ph += "?"
					opts.Args = append(opts.Args, string(st))
				}
				opts.Where = "t.status IN (" + ph + ")"
				opts.IncludeClosed = true
			}
			ts, err := svc.ListTasks(ctx, opts)
			if err != nil {
				return err
			}
			return output.Tasks(a.stdout, format(), ts, all || opts.RepositoryID == 0)
		},
	}
	format = output.Flags(cmd)
	f := cmd.Flags()
	f.StringVarP(&q, "query", "q", "", "query (syntax above)")
	f.BoolVarP(&all, "all-repos", "A", false, "list all repositories")
	f.StringSliceVarP(&statuses, "status", "s", nil, "filter by status (repeatable)")
	f.StringVar(&sort, "sort", "", "order: created (default), updated or priority")
	f.IntVarP(&limit, "limit", "n", 0, "maximum number of tasks (0 = no limit)")
	return cmd
}
