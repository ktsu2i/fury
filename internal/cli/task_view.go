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
		Short: "タスク1件の詳細を表示する",
		Long: `タスク1件の本文、notes、label、紐付いたRunとPRを表示します。IDは全リポジトリで一意なので、どこからでも参照できます。
--for-agent はクラウドセッションに渡すプロンプト（タスクの内容、ブランチ、PRへの Task-ID 行の書き方）を出します。`,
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
	cmd.Flags().BoolVar(&forAgent, "for-agent", false, "クラウドセッションに渡すプロンプトを出す")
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
		Short: "タスクを一覧する",
		Long: `タスクを一覧します。既定では現在のリポジトリの、doneとdismissed以外のタスクを新しい順に出します。
リポジトリの外で実行するとすべてのリポジトリが対象です。

-q でクエリを渡せます。語はANDで組み合わさり、先頭の - で否定します。
  repo:blog  repo:owner/name        リポジトリ（指定すると現在のリポジトリに限らない）
  status:inbox  status:todo,in-progress
  priority:high
  type:bug  area:auth               それ以外の key:value はlabel
  created:today  created:yesterday  created:7d  created:>2026-12-01
  created:2026-12-01..2026-12-10  updated:<3d
  is:unseen  is:seen  is:updated  is:open  is:closed  is:stalled
  id:TASK-142
  sort:created  sort:updated  sort:priority
  refresh  "refresh token"          それ以外の語は全文検索（タイトル、本文、notes）
status: か is:open / is:closed を指定しない限り、doneとdismissedは出ません。

--sort priority はclaimで取り出される順（priorityの高い順、同じなら古い順）です。`,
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
	f.StringVarP(&q, "query", "q", "", "クエリ（上の文法）")
	f.BoolVarP(&all, "all-repos", "A", false, "すべてのリポジトリを対象にする")
	f.StringSliceVarP(&statuses, "status", "s", nil, "statusで絞り込む（複数可）")
	f.StringVar(&sort, "sort", "", "並び順: created（既定） / updated / priority")
	f.IntVarP(&limit, "limit", "n", 0, "最大件数（0は無制限）")
	return cmd
}
