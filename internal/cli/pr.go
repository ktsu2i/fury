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
	cmd.AddCommand(newPRSyncCmd(a))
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
