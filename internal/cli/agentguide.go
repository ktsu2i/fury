package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/agentguide"
)

func newAgentGuideCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "agent-guide",
		Short: "Print the guide for Agents as Markdown",
		Long: `Prints the Scout and Dispatch procedures, the query syntax, the JSON shapes and the
labels from fury.yaml as Markdown, ready for an Agent's system prompt or a Skill.`,
		Example: `  fury agent-guide
  fury agent-guide > .claude/skills/fury/SKILL.md`,
		Args:    cobra.NoArgs,
		GroupID: groupSetup,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			cfg, err := a.config(ctx)
			if err != nil {
				return err
			}
			r, _, err := a.optionalRepo(ctx)
			if err != nil {
				return err
			}
			fmt.Fprint(a.stdout, agentguide.Guide(r.FullName, cfg))
			return nil
		},
	}
}
