package cli

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/service"
)

// exitNothingToClaim is the exit code of claim --next when the queue is empty.
const exitNothingToClaim = 2

func newTaskClaimCmd(a *app) *cobra.Command {
	var (
		next       bool
		all        bool
		agent      string
		sessionURL string
		lease      time.Duration
		format     func() output.Format
	)
	cmd := &cobra.Command{
		Use:   "claim [id] --next",
		Short: "タスクの実行権を確保する",
		Long: `todoのタスクの実行権をleaseで確保し、Runを作ってタスクをin-progressにします。
--next はpriorityの高い順、同じなら古い順に次のタスクを取り出します。複数のAgentが同時に呼んでも同じタスクは渡りません。

claimできるタスクがないときは終了コード 2 を返します（--json では {"task":null,"run":null}）。
leaseは既定で1時間です。長い作業では fury run update <run> --extend で延ばしてください。
期限が切れてもPRがないタスクはStalledとして人間に見えます。

作業はRunのbranch（fury/TASK-142-…）で行い、PRの本文かコミットに「Task-ID: TASK-142」と書くと、PRとタスクが紐付きます。`,
		Example: `  fury task claim --next --agent claude --json
  fury task claim TASK-142 --agent codex
  fury task claim --next --all-repos --lease 2h`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if next == (len(args) == 1) {
				return errors.New("pass either a task id or --next")
			}
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			opts := service.ClaimOptions{Agent: agent, SessionURL: sessionURL, Lease: lease}
			if len(args) == 1 {
				if opts.TaskID, err = domain.ParseTaskID(args[0]); err != nil {
					return err
				}
			} else if !all {
				repo, ok, err := a.optionalRepo(ctx)
				if err != nil {
					return err
				}
				if ok {
					opts.RepositoryID = repo.ID
				}
			}
			c, err := svc.Claim(ctx, opts)
			if errors.Is(err, service.ErrNothingToClaim) {
				if format() == output.JSON {
					fmt.Fprintln(a.stdout, `{"task":null,"run":null}`)
				} else {
					fmt.Fprintln(a.stderr, "claimできるtodoのタスクはありません")
				}
				return &exitError{code: exitNothingToClaim, err: err, quiet: true}
			}
			if err != nil {
				return err
			}
			switch format() {
			case output.JSON:
				return output.WriteJSON(a.stdout, c)
			case output.Compact:
				fmt.Fprintf(a.stdout, "%s run=%d branch=%s lease=%s\n", output.CompactTask(c.Task, true), c.Run.ID, c.Run.Branch, c.Run.LeaseExpiresAt)
				return nil
			case output.MD:
				fmt.Fprint(a.stdout, output.TaskMarkdown(c.Task))
				fmt.Fprintf(a.stdout, "\n- Run: %d\n- Branch: %s\n", c.Run.ID, c.Run.Branch)
				return nil
			}
			fmt.Fprintf(a.stdout, "%s をclaimしました\t%s\n", c.Task.ID, c.Task.Title)
			fmt.Fprintf(a.stdout, "Run #%d · branch %s · lease %s まで\n", c.Run.ID, c.Run.Branch, output.LocalTime(c.Run.LeaseExpiresAt))
			return nil
		},
	}
	format = output.Flags(cmd)
	f := cmd.Flags()
	f.BoolVar(&next, "next", false, "次のtodoのタスクを取り出す")
	f.BoolVarP(&all, "all-repos", "A", false, "すべてのリポジトリから取り出す")
	f.StringVar(&agent, "agent", defaultAgent(), "実行するAgentの名前（既定は $FURY_ACTOR か claude）")
	f.StringVar(&sessionURL, "session-url", "", "クラウドセッションのURL")
	f.DurationVar(&lease, "lease", service.DefaultLease, "leaseの長さ")
	return cmd
}

func defaultAgent() string {
	if v := os.Getenv("FURY_ACTOR"); v != "" {
		return v
	}
	return "claude"
}
