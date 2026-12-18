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
		Short: "Print the guide for Agents as Markdown",
		Long: `Prints the Scout and Dispatch procedures, the query syntax, the JSON shapes and this
repository's labels as Markdown, ready for an Agent's system prompt or a Skill.`,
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
