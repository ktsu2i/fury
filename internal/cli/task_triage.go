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
		Short: "タスクを採用してtodoにする",
		Long: `inboxのタスクを採用してtodoにします。todoになったタスクはDispatchがclaimで取り出します。
IDは複数指定でき、1つでも採用できないものがあれば何も変えません。却下したタスクを採用し直すこともできます。`,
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
		Short: "タスクを却下してdismissedにする",
		Long: `inboxかtodoのタスクを却下します。--note で理由を書くと、タスクのnotesに残ります。
却下したタスクも類似検索の対象に残るので、Scoutが同じものを起票し直すのを防げます。`,
		Example: `  fury task dismiss TASK-150
  fury task dismiss TASK-150 TASK-151 --note "仕様どおりの挙動"`,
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
	cmd.Flags().StringVarP(&note, "note", "m", "", "却下の理由（notesに残る）")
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
		Short: "タスクを既読にする",
		Long: `タスクを既読にします。--unseen で未読に戻します。
-q を渡すと、クエリに一致するタスクをまとめて既読にします（現在のリポジトリが対象。--all-repos で全体）。`,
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
			state := "既読"
			if unseen {
				state = "未読"
			}
			fmt.Fprintf(a.stdout, "%d件を%sにしました\n", n, state)
			return nil
		},
	}
	cmd.Flags().BoolVar(&unseen, "unseen", false, "未読に戻す")
	cmd.Flags().StringVarP(&q, "query", "q", "", "クエリに一致するタスクを対象にする")
	cmd.Flags().BoolVarP(&all, "all-repos", "A", false, "-q をすべてのリポジトリに適用する")
	return cmd
}
