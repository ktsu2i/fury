package cli

import (
	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/service"
)

func newTaskSearchCmd(a *app) *cobra.Command {
	var (
		format func() output.Format
		opts   service.SearchOptions
		all    bool
	)
	cmd := &cobra.Command{
		Use:   "search [words]...",
		Short: "Full-text search tasks",
		Long: `Searches titles, bodies and notes, best match first.
Done and dismissed tasks are included, because the search is for finding duplicates.

Words are ANDed; --any ORs them. Words of 3 or more characters use the full-text
index; shorter ones match as substrings. --file looks for a path written in a body or note.

Before filing a task, a Scout should search several times with different wording.
If a duplicate turns up, append to it with fury task append instead of filing a new one.`,
		Example: `  fury task search refresh token --compact
  fury task search expired invalid --any
  fury task search --file src/auth/refresh.ts --compact
  fury task search rss --all-repos --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			opts.Words = args
			showRepo := all
			if !all {
				repo, ok, err := a.optionalRepo(ctx)
				if err != nil {
					return err
				}
				if ok {
					opts.RepositoryID = repo.ID
				} else {
					showRepo = true
				}
			}
			ts, err := svc.SearchTasks(ctx, opts)
			if err != nil {
				return err
			}
			return output.Tasks(a.stdout, format(), ts, showRepo)
		},
	}
	format = output.Flags(cmd)
	f := cmd.Flags()
	f.BoolVar(&opts.Any, "any", false, "match any word (OR)")
	f.StringVar(&opts.File, "file", "", "find tasks whose body or notes mention this path")
	f.BoolVarP(&all, "all-repos", "A", false, "search all repositories")
	f.IntVarP(&opts.Limit, "limit", "n", 20, "maximum number of results (0 = no limit)")
	return cmd
}
