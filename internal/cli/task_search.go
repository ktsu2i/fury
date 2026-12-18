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
		Short: "タスクを全文検索する",
		Long: `タイトル、本文、notesを全文検索し、一致度の高い順に出します。
重複の確認に使うため、doneとdismissedのタスクも対象に含めます。

語は既定でANDです。--any でORにします。3文字以上の語は全文検索、2文字以下は部分一致で探します。
--file は本文やnotesに書かれたパスを探します。

Scoutは起票の前に、言い回しを変えた検索を何度か組み合わせて重複を確認してください。
見つかったら新しく起票せず、fury task append で追記します。`,
		Example: `  fury task search refresh token --compact
  fury task search トークン 期限切れ --any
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
	f.BoolVar(&opts.Any, "any", false, "どれか1語に一致すればよい（OR）")
	f.StringVar(&opts.File, "file", "", "本文やnotesに書かれたパスで探す")
	f.BoolVarP(&all, "all-repos", "A", false, "すべてのリポジトリを対象にする")
	f.IntVarP(&opts.Limit, "limit", "n", 20, "最大件数（0は無制限）")
	return cmd
}
