package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/agentguide"
	"github.com/ktsu2i/fury/internal/config"
)

func newAgentGuideCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "agent-guide",
		Short: "Agent向けの使い方をMarkdownで出力する",
		Long: `ScoutとDispatchの手順、クエリ文法、JSONの形、このリポジトリのlabel定義をMarkdownで出力します。
Agentのシステムプロンプトや Skill にそのまま渡せます。`,
		Example: `  fury agent-guide
  fury agent-guide > .claude/skills/fury/SKILL.md`,
		Args:    cobra.NoArgs,
		GroupID: groupSetup,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			repoName, cfg := "", config.Default()
			if _, ok, err := a.optionalRepo(ctx); err != nil {
				return err
			} else if ok {
				r, c, err := a.currentRepo(ctx)
				if err != nil {
					return err
				}
				repoName, cfg = r.FullName, c
			}
			md, err := agentguide.Guide(repoName, cfg)
			if err != nil {
				return err
			}
			fmt.Fprint(a.stdout, md)
			return nil
		},
	}
}
