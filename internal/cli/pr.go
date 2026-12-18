package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/service"
)

func newPRCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "pr",
		Short:   "Sync GitHub pull requests and link them to tasks",
		GroupID: groupPR,
	}
	cmd.AddCommand(newPRSyncCmd(a), newPRListCmd(a), newPRLinkCmd(a))
	return cmd
}

func newPRSyncCmd(a *app) *cobra.Command {
	var (
		all    bool
		full   bool
		format func() output.Format
	)
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Fetch pull requests from GitHub and link them to tasks",
		Long: `Fetches pull requests from GitHub and links them to tasks. Authentication is left to the gh CLI (gh auth login).

A PR is linked to a task when
  - its branch name contains TASK-142 (e.g. fury/TASK-142-…), or
  - its body or a commit message has a "Task-ID: TASK-142" line.

Linked tasks follow their PR: an open PR moves the task to in-review, a merge to done,
and closing without merging back to todo.
Only PRs updated since the last sync are fetched; --full fetches the latest 200 again.
fury browser syncs on its own while it runs; otherwise call this from the Dispatch loop.`,
		Example: `  fury pr sync
  fury pr sync --all-repos --json
  fury pr sync --full`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			var repos []service.Repository
			if all {
				if repos, err = svc.ListRepositories(ctx); err != nil {
					return err
				}
			} else {
				r, _, err := a.currentRepo(ctx)
				if err != nil {
					return err
				}
				repos = []service.Repository{r}
			}
			var results []service.SyncResult
			var errs []error
			for _, r := range repos {
				res, err := svc.SyncPRs(ctx, a.github(), r.ID, full)
				if err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", r.FullName, err))
					continue
				}
				results = append(results, res)
			}
			if format() == output.JSON {
				if results == nil {
					results = []service.SyncResult{}
				}
				if err := output.WriteJSON(a.stdout, results); err != nil {
					return err
				}
			} else {
				for _, res := range results {
					fmt.Fprintf(a.stdout, "%s: synced %d pull request(s)\n", res.Repository, res.PRs)
					if len(res.Linked) > 0 {
						fmt.Fprintf(a.stdout, "  linked: %s\n", strings.Join(res.Linked, ", "))
					}
					for _, c := range res.Transitions {
						fmt.Fprintf(a.stdout, "  %s: %s → %s (#%d)\n", c.TaskID, c.From, c.To, c.PR)
					}
				}
			}
			return errors.Join(errs...)
		},
	}
	format = output.Flags(cmd)
	cmd.Flags().BoolVarP(&all, "all-repos", "A", false, "sync every registered repository")
	cmd.Flags().BoolVar(&full, "full", false, "ignore the last sync time and fetch again")
	return cmd
}

func newPRListCmd(a *app) *cobra.Command {
	var (
		all    bool
		groups []string
		flags  = map[string]*bool{}
		limit  int
		format func() output.Format
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List pull requests by group",
		Long: `Lists synced pull requests, grouped only by what GitHub reports about them.
Run fury pr sync first for the latest state.

  Ready to merge    approved, CI passing
  Needs my review   CI passing, not approved yet
  Needs fixes       CI failed, changes requested or conflicting
  Waiting for CI    CI running
  Draft             draft

All open pull requests are listed by default; the flags narrow it to groups.`,
		Example: `  fury pr list
  fury pr list --needs-review --ready
  fury pr list --needs-fixes --json
  fury pr list --group merged`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			opts := service.PRListOptions{Limit: limit}
			for name, on := range flags {
				if *on {
					groups = append(groups, name)
				}
			}
			for _, g := range groups {
				pg, err := service.ParsePRGroup(g)
				if err != nil {
					return err
				}
				opts.Groups = append(opts.Groups, pg)
			}
			showRepo := all
			if !all {
				r, ok, err := a.optionalRepo(ctx)
				if err != nil {
					return err
				}
				if ok {
					opts.RepositoryID = r.ID
				} else {
					showRepo = true
				}
			}
			prs, err := svc.ListPRs(ctx, opts)
			if err != nil {
				return err
			}
			return printPRs(a, format(), prs, showRepo)
		},
	}
	format = output.Flags(cmd)
	f := cmd.Flags()
	for _, x := range []struct{ name, help string }{
		{"ready", "Ready to merge"}, {"needs-review", "Needs my review"}, {"needs-fixes", "Needs fixes"},
		{"waiting", "Waiting for CI"}, {"draft", "Draft"},
	} {
		flags[x.name] = f.Bool(x.name, false, "show "+x.help+" pull requests")
	}
	f.StringSliceVar(&groups, "group", nil, "groups (ready, needs-review, needs-fixes, waiting, draft, merged, closed)")
	f.BoolVarP(&all, "all-repos", "A", false, "list all repositories")
	f.IntVarP(&limit, "limit", "n", 0, "maximum number of pull requests (0 = no limit)")
	return cmd
}

func printPRs(a *app, f output.Format, prs []service.PullRequest, showRepo bool) error {
	switch f {
	case output.JSON:
		return output.WriteJSON(a.stdout, prs)
	case output.Compact:
		for _, p := range prs {
			repo := ""
			if showRepo {
				repo = p.Repository + " "
			}
			tasks := ""
			if len(p.Tasks) > 0 {
				tasks = " tasks=" + strings.Join(p.Tasks, ",")
			}
			fmt.Fprintf(a.stdout, "%s#%d %s ci=%s review=%s %s%s\n", repo, p.Number, p.Group, p.CIState, orDash(p.ReviewDecision), p.Title, tasks)
		}
		return nil
	}
	if len(prs) == 0 {
		fmt.Fprintln(a.stdout, "No matching pull requests")
		return nil
	}
	cur := ""
	for _, p := range prs {
		if p.Group != cur {
			if cur != "" {
				fmt.Fprintln(a.stdout)
			}
			cur = p.Group
			if f == output.MD {
				fmt.Fprintf(a.stdout, "## %s\n\n", p.GroupLabel)
			} else {
				fmt.Fprintln(a.stdout, p.GroupLabel)
			}
		}
		repo := ""
		if showRepo {
			repo = p.Repository
		}
		tasks := ""
		if len(p.Tasks) > 0 {
			tasks = " [" + strings.Join(p.Tasks, ", ") + "]"
		}
		if f == output.MD {
			fmt.Fprintf(a.stdout, "- [%s#%d %s](%s)%s\n", repo, p.Number, p.Title, p.URL, tasks)
		} else {
			fmt.Fprintf(a.stdout, "  %s#%-5d %s%s  (CI %s)\n", repo, p.Number, p.Title, tasks, p.CIState)
		}
	}
	return nil
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func newPRLinkCmd(a *app) *cobra.Command {
	var unlink bool
	cmd := &cobra.Command{
		Use:   "link <pr-number> <task-id>",
		Short: "Link a pull request to a task by hand",
		Long: `Links a pull request that neither its branch name nor a Task-ID line linked. The task
then follows the PR's state. The PR must be synced already (fury pr sync).
--unlink removes the link.`,
		Example: `  fury pr link 31 TASK-142
  fury pr link 31 TASK-142 --unlink`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			var num int64
			if _, err := fmt.Sscan(strings.TrimPrefix(args[0], "#"), &num); err != nil {
				return fmt.Errorf("invalid PR number %q", args[0])
			}
			ids, err := service.ParseIDs(args[1:])
			if err != nil {
				return err
			}
			if len(ids) != 1 {
				return errors.New("give one task id")
			}
			repo, _, err := a.currentRepo(ctx)
			if err != nil {
				return err
			}
			svc, _ := a.service(ctx)
			pr, ch, err := svc.LinkPR(ctx, repo.ID, num, ids[0], unlink)
			if err != nil {
				return err
			}
			if unlink {
				fmt.Fprintf(a.stdout, "Unlinked #%d from %s\n", pr.Number, args[1])
				return nil
			}
			fmt.Fprintf(a.stdout, "Linked #%d to %s\n", pr.Number, strings.ToUpper(args[1]))
			if ch != nil {
				fmt.Fprintf(a.stdout, "  %s: %s → %s\n", ch.TaskID, ch.From, ch.To)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&unlink, "unlink", false, "remove the link")
	return cmd
}
