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
		Short:   "GitHubのPull Requestを同期し、タスクと紐付ける",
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
		Short: "GitHubからPRを取り込み、タスクと紐付ける",
		Long: `GitHubからPRを取り込み、タスクと紐付けます。認証は gh CLI に任せます（gh auth login）。

紐付けは2通りです。
  - ブランチ名に TASK-142 を含む（fury/TASK-142-… など）
  - PRの本文かコミットメッセージに「Task-ID: TASK-142」の行がある

紐付いたタスクはPRの状態で進みます。PRが出るとin-review、マージでdone、マージせずに閉じるとtodoに戻ります。
前回の同期以降に更新されたPRだけを取ります。--full で最新200件を取り直します。
fury browser の起動中は自動で同期します。起動していないときは、Dispatchのループからこのコマンドを呼んでください。`,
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
					fmt.Fprintf(a.stdout, "%s: %d件のPRを同期しました\n", res.Repository, res.PRs)
					if len(res.Linked) > 0 {
						fmt.Fprintf(a.stdout, "  紐付け: %s\n", strings.Join(res.Linked, ", "))
					}
					for _, c := range res.Transitions {
						fmt.Fprintf(a.stdout, "  %s: %s → %s（#%d）\n", c.TaskID, c.From, c.To, c.PR)
					}
				}
			}
			return errors.Join(errs...)
		},
	}
	format = output.Flags(cmd)
	cmd.Flags().BoolVarP(&all, "all-repos", "A", false, "登録されたすべてのリポジトリを同期する")
	cmd.Flags().BoolVar(&full, "full", false, "前回の同期時刻を無視して取り直す")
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
		Short: "PRをグループ別に一覧する",
		Long: `同期済みのPRを、GitHubから取れる状態だけでグループに分けて一覧します。最新にするには先に fury pr sync を実行してください。

  Ready to merge    承認済みでCIが通っている
  Needs my review   CIが通り、まだ承認されていない
  Needs fixes       CIの失敗、変更の要求、コンフリクトのどれか
  Waiting for CI    CIが実行中
  Draft             ドラフト

既定ではopenのPRをすべて出します。フラグでグループを絞れます。`,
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
		flags[x.name] = f.Bool(x.name, false, x.help+" のPRを出す")
	}
	f.StringSliceVar(&groups, "group", nil, "グループ（ready, needs-review, needs-fixes, waiting, draft, merged, closed）")
	f.BoolVarP(&all, "all-repos", "A", false, "すべてのリポジトリを対象にする")
	f.IntVarP(&limit, "limit", "n", 0, "最大件数（0は無制限）")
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
		fmt.Fprintln(a.stdout, "該当するPRはありません")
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
		Short: "PRとタスクを手動で紐付ける",
		Long: `ブランチ名やTask-ID行で紐付かなかったPRを、手動でタスクに紐付けます。紐付けるとPRの状態がタスクに反映されます。
PRは同期済みである必要があります（fury pr sync）。--unlink で紐付けを外します。`,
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
				fmt.Fprintf(a.stdout, "#%d と %s の紐付けを外しました\n", pr.Number, args[1])
				return nil
			}
			fmt.Fprintf(a.stdout, "#%d を %s に紐付けました\n", pr.Number, strings.ToUpper(args[1]))
			if ch != nil {
				fmt.Fprintf(a.stdout, "  %s: %s → %s\n", ch.TaskID, ch.From, ch.To)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&unlink, "unlink", false, "紐付けを外す")
	return cmd
}
