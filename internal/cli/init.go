package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/config"
)

func newInitCmd(a *app) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create fury.yaml and register the repository",
		Long: `Writes fury.yaml at the root of the current git repository and registers the
repository in ~/.fury/fury.db. An existing fury.yaml is kept; it is only validated.`,
		Example: `  fury init
  fury init --force   # overwrite fury.yaml with the template`,
		Args:    cobra.NoArgs,
		GroupID: groupSetup,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			repo, err := config.DetectRepo(ctx, a.dir)
			if errors.Is(err, config.ErrNotRepository) {
				return errors.New("fury init must run inside a git repository")
			}
			if err != nil {
				return err
			}
			path := filepath.Join(repo.Root, config.FileName)
			_, statErr := os.Stat(path)
			exists := statErr == nil
			if !exists || force {
				if err := os.WriteFile(path, []byte(config.InitTemplate), 0o644); err != nil {
					return fmt.Errorf("write %s: %w", config.FileName, err)
				}
			}
			cfg, err := config.Load(repo.Root)
			if err != nil {
				return err
			}
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			r, err := svc.EnsureRepository(ctx, repo, cfg)
			if err != nil {
				return err
			}
			switch {
			case exists && !force:
				fmt.Fprintf(a.stdout, "%s already exists; validated it\n", path)
			default:
				fmt.Fprintf(a.stdout, "Created %s\n", path)
			}
			fmt.Fprintf(a.stdout, "Registered %s\n", r.FullName)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "overwrite an existing fury.yaml with the template")
	return cmd
}
