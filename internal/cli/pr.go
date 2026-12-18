package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/service"
)

func newPRCmd(a *app) *cobra.Command {
	p := &cobra.Command{Use: "pr", Short: "Manage independent GitHub pull requests", GroupID: groupPR}
	list := &cobra.Command{Use: "list", Short: "List cached pull requests", Args: cobra.NoArgs}
	sync := &cobra.Command{Use: "sync", Short: "Refresh the local GitHub cache", Args: cobra.NoArgs}
	var group string
	var limit int
	list.Flags().StringVar(&group, "group", "", "PR group, e.g. ready-to-merge")
	list.Flags().IntVar(&limit, "limit", 0, "maximum results")
	for _, c := range []*cobra.Command{list, sync} {
		var all bool
		c.Flags().BoolVar(&all, "all-repos", false, "all repositories")
		format := output.Flags(c)
		c.RunE = func(cmd *cobra.Command, _ []string) error {
			svc, err := a.service(cmd.Context())
			if err != nil {
				return err
			}
			repo, err := a.scope(cmd, all)
			if err != nil {
				return err
			}
			var rows []service.PR
			if cmd == sync {
				rows, err = svc.Sync(cmd.Context(), a.github(), repo)
			} else {
				rows, err = service.PRs(repo, group, limit)
			}
			if err != nil {
				return err
			}
			if format() == output.JSON {
				return output.WriteJSON(a.stdout, rows)
			}
			for _, r := range rows {
				if format() == output.MD {
					fmt.Fprint(a.stdout, "- ")
				}
				fmt.Fprintf(a.stdout, "%s #%d %s · %s · CI %s · review %s · %s\n", r.Repo, r.Number, r.Title, r.Group.Label(), r.CI, r.Review, r.Mergeable)
			}
			return nil
		}
		p.AddCommand(c)
	}
	return p
}
