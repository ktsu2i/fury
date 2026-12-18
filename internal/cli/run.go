package cli

import (
	"errors"
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/service"
)

func newRunCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "run",
		Short:   "Agentの実行（Run）を記録する",
		Long:    `claimで作られたRunを更新します。<run> にはRunの番号か、タスクのID（TASK-142。そのタスクの実行中のRun）を渡せます。`,
		GroupID: groupRun,
	}
	cmd.AddCommand(newRunUpdateCmd(a), newRunEndCmd(a, "finish"), newRunEndCmd(a, "release"), newRunListCmd(a))
	return cmd
}

func printRun(a *app, f output.Format, r service.Run) error {
	switch f {
	case output.JSON:
		return output.WriteJSON(a.stdout, r)
	case output.Compact, output.MD:
		fmt.Fprintf(a.stdout, "run=%d %s %s %s lease=%s\n", r.ID, r.TaskID, r.State, r.Branch, r.LeaseExpiresAt)
		return nil
	}
	fmt.Fprintf(a.stdout, "Run #%d (%s) %s · lease %s まで\n", r.ID, r.TaskID, r.State, output.LocalTime(r.LeaseExpiresAt))
	return nil
}

func newRunUpdateCmd(a *app) *cobra.Command {
	var (
		sessionURL string
		extend     time.Duration
		format     func() output.Format
	)
	cmd := &cobra.Command{
		Use:   "update <run>",
		Short: "セッションURLを記録し、leaseを延ばす",
		Example: `  fury run update TASK-142 --session-url https://claude.ai/code/session_abc
  fury run update 12 --extend 1h`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			r, err := svc.ResolveRun(ctx, args[0])
			if err != nil {
				return err
			}
			in := service.UpdateRunInput{Extend: extend}
			if cmd.Flags().Changed("session-url") {
				in.SessionURL = &sessionURL
			}
			if in.SessionURL == nil && in.Extend <= 0 {
				return errors.New("pass --session-url and/or --extend")
			}
			r, err = svc.UpdateRun(ctx, r.ID, in)
			if err != nil {
				return err
			}
			return printRun(a, format(), r)
		},
	}
	format = output.Flags(cmd)
	cmd.Flags().StringVar(&sessionURL, "session-url", "", "クラウドセッションのURL")
	cmd.Flags().DurationVar(&extend, "extend", 0, "leaseを今からこの長さに延ばす（例: 1h）")
	return cmd
}

func newRunEndCmd(a *app, kind string) *cobra.Command {
	var (
		note   string
		format func() output.Format
	)
	cmd := &cobra.Command{Args: cobra.ExactArgs(1)}
	if kind == "finish" {
		cmd.Use = "finish <run>"
		cmd.Short = "Runを完了にする"
		cmd.Long = `作業を終えたRunを完了にします。タスクはPRが見つかるまでin-progressのままで、PRが出ないままならStalledとして人間に見えます。
PRを出したら、本文かコミットに「Task-ID: TASK-142」を書いてください。`
		cmd.Example = `  fury run finish TASK-142
  fury run finish 12 --note "PR #31 を出した"`
	} else {
		cmd.Use = "release <run>"
		cmd.Short = "実行権を手放し、タスクをtodoに戻す"
		cmd.Long = "作業を続けられないときに実行権を手放します。タスクはtodoに戻り、次のclaimで再び取り出されます。--note で理由を残してください。"
		cmd.Example = `  fury run release TASK-142 --note "依存ライブラリの更新が先に必要"`
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		svc, err := a.service(ctx)
		if err != nil {
			return err
		}
		r, err := svc.ResolveRun(ctx, args[0])
		if err != nil {
			return err
		}
		if kind == "finish" {
			r, err = svc.FinishRun(ctx, r.ID, note, actor())
		} else {
			r, err = svc.ReleaseRun(ctx, r.ID, note, actor())
		}
		if err != nil {
			return err
		}
		return printRun(a, format(), r)
	}
	format = output.Flags(cmd)
	cmd.Flags().StringVarP(&note, "note", "m", "", "タスクのnotesに残すメモ")
	return cmd
}

func newRunListCmd(a *app) *cobra.Command {
	var (
		active bool
		all    bool
		limit  int
		format func() output.Format
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Runを一覧する",
		Example: `  fury run list --active
  fury run list --all-repos --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			var repoID int64
			if !all {
				repo, ok, err := a.optionalRepo(ctx)
				if err != nil {
					return err
				}
				if ok {
					repoID = repo.ID
				}
			}
			runs, err := svc.ListRuns(ctx, active, repoID, limit)
			if err != nil {
				return err
			}
			switch format() {
			case output.JSON:
				return output.WriteJSON(a.stdout, runs)
			case output.Compact, output.MD:
				for _, r := range runs {
					exp := ""
					if r.Expired {
						exp = " [expired]"
					}
					fmt.Fprintf(a.stdout, "run=%d %s %s %s %s%s %s\n", r.ID, r.TaskID, r.State, r.Agent, r.Branch, exp, r.TaskTitle)
				}
				return nil
			}
			if len(runs) == 0 {
				fmt.Fprintln(a.stdout, "Runはありません")
				return nil
			}
			tw := tabwriter.NewWriter(a.stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "RUN\tTASK\tSTATE\tAGENT\tLEASE\tTITLE")
			for _, r := range runs {
				lease := output.LocalTime(r.LeaseExpiresAt)
				if r.Expired {
					lease += " (期限切れ)"
				}
				if r.State != "running" {
					lease = "-"
				}
				fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\n", r.ID, r.TaskID, r.State, r.Agent, lease, r.TaskTitle)
			}
			return tw.Flush()
		},
	}
	format = output.Flags(cmd)
	cmd.Flags().BoolVar(&active, "active", false, "実行中のRunだけを出す")
	cmd.Flags().BoolVarP(&all, "all-repos", "A", false, "すべてのリポジトリを対象にする")
	cmd.Flags().IntVarP(&limit, "limit", "n", 50, "最大件数（0は無制限）")
	return cmd
}
