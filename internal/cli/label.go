package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/config"
)

func newLabelCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "label",
		Short:   "Show label definitions",
		GroupID: groupTask,
	}
	cmd.AddCommand(newLabelListCmd(a))
	return cmd
}

// labelList is the JSON shape of fury label list.
type labelList struct {
	Repository string              `json:"repository,omitempty"` // the current repository, if any
	Groups     []config.LabelGroup `json:"groups"`
	Priorities config.Priorities   `json:"priorities"`
}

func newLabelListCmd(a *app) *cobra.Command {
	var format func() output.Format
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List labels and their descriptions",
		Long: `Lists the label groups, values and descriptions defined in fury.yaml, and the priority levels.
A task can carry only one value of a group marked single: true.
Agents should fetch this with --json before filing tasks and use only defined labels.`,
		Example: `  fury label list
  fury label list --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			cfg, err := a.config(ctx)
			if err != nil {
				return err
			}
			repo, _, err := a.optionalRepo(ctx)
			if err != nil {
				return err
			}
			groups := cfg.Labels
			if groups == nil {
				groups = []config.LabelGroup{}
			}
			list := labelList{Repository: repo.FullName, Groups: groups, Priorities: cfg.Priorities}
			switch format() {
			case output.JSON:
				return output.WriteJSON(a.stdout, list)
			case output.MD:
				for _, g := range groups {
					fmt.Fprintf(a.stdout, "## %s\n\n", g.Name)
					if g.Description != "" {
						fmt.Fprintf(a.stdout, "%s\n\n", g.Description)
					}
					for _, v := range g.Values {
						fmt.Fprintf(a.stdout, "- `%s:%s` %s\n", g.Name, v.Name, v.Description)
					}
					fmt.Fprintln(a.stdout)
				}
				return nil
			case output.Compact:
				for _, g := range groups {
					for _, v := range g.Values {
						fmt.Fprintf(a.stdout, "%s:%s\t%s\n", g.Name, v.Name, v.Description)
					}
				}
				return nil
			}
			if len(groups) == 0 {
				fmt.Fprintln(a.stdout, "No labels defined (labels in fury.yaml)")
			}
			for _, g := range groups {
				head := g.Name
				if g.Description != "" {
					head += "  " + g.Description
				}
				if g.Single {
					head += " (single)"
				}
				fmt.Fprintln(a.stdout, head)
				for _, v := range g.Values {
					fmt.Fprintf(a.stdout, "  %s:%s\t%s\n", g.Name, v.Name, v.Description)
				}
			}
			fmt.Fprintf(a.stdout, "\npriority: %v (default %s)\n", cfg.Priorities.Values, cfg.Priorities.Default)
			return nil
		},
	}
	format = output.Flags(cmd)
	return cmd
}
