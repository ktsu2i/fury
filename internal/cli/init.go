package cli

import (
	"context"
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
		Short: "Create fury.yaml and use it for every repository",
		Long: `Writes fury.yaml at the root of the current git repository (or in the current
directory outside one) and registers it in ~/.fury/fury.db as the configuration
of every repository. Run it where you manage tasks, such as a repository kept
for that; running it elsewhere later moves the configuration there.

An existing fury.yaml is kept; it is only validated. The repositories listed in
its repos are registered.`,
		Example: `  cd ~/repos/tasks
  fury init
  fury init --force   # overwrite fury.yaml with the template`,
		Args:    cobra.NoArgs,
		GroupID: groupSetup,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			dir, err := configDir(ctx, a)
			if err != nil {
				return err
			}
			path := filepath.Join(dir, config.FileName)
			_, statErr := os.Stat(path)
			exists := statErr == nil
			if !exists || force {
				if err := os.WriteFile(path, []byte(config.InitTemplate), 0o644); err != nil {
					return fmt.Errorf("write %s: %w", config.FileName, err)
				}
			}
			cfg, err := config.Load(dir)
			if err != nil {
				return err
			}
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			prev, err := svc.ConfigDir(ctx)
			if err != nil {
				return err
			}
			if err := svc.SetConfigDir(ctx, dir); err != nil {
				return err
			}
			if err := svc.ApplyConfig(ctx, cfg); err != nil {
				return err
			}
			if exists && !force {
				fmt.Fprintf(a.stdout, "%s already exists; validated it\n", path)
			} else {
				fmt.Fprintf(a.stdout, "Created %s\n", path)
			}
			if prev != "" && prev != dir {
				fmt.Fprintf(a.stdout, "Moved the configuration from %s\n", prev)
			}
			fmt.Fprintln(a.stdout, "Every repository now uses this fury.yaml")
			for _, r := range cfg.Repos {
				fmt.Fprintf(a.stdout, "Registered %s\n", r.FullName())
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "overwrite an existing fury.yaml with the template")
	return cmd
}

// configDir is where fury init puts fury.yaml: the root of the git
// repository around the working directory, or the directory itself. The
// path has its symlinks resolved, as git reports repository roots.
func configDir(ctx context.Context, a *app) (string, error) {
	if root, err := config.RepoRoot(ctx, a.dir); err == nil {
		return root, nil
	}
	return filepath.EvalSymlinks(a.dir)
}
