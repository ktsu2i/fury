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
		Short: "リポジトリに fury.yaml を作り、DBに登録する",
		Long: `現在のgitリポジトリのルートに fury.yaml を作り、リポジトリを ~/.fury/fury.db に登録します。
fury.yaml がすでにあれば書き換えず、内容を検証して登録だけを行います。`,
		Example: `  fury init
  fury init --force   # fury.yaml を雛形で上書きする`,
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
				fmt.Fprintf(a.stdout, "%s はすでにあります。内容を検証しました\n", path)
			default:
				fmt.Fprintf(a.stdout, "%s を作りました\n", path)
			}
			fmt.Fprintf(a.stdout, "%s を登録しました\n", r.FullName)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "既存の fury.yaml を雛形で上書きする")
	return cmd
}
