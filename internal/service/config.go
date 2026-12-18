package service

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

// settingConfigDir is the settings key of the directory holding fury.yaml.
const settingConfigDir = "config_dir"

// ConfigDir returns the directory of the fury.yaml shared by every
// repository, or "" when fury init has not registered one.
func (s *Service) ConfigDir(ctx context.Context) (string, error) {
	dir, err := s.q.GetSetting(ctx, settingConfigDir)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return dir, err
}

// SetConfigDir registers dir as the directory of fury.yaml.
func (s *Service) SetConfigDir(ctx context.Context, dir string) error {
	return s.q.SetSetting(ctx, sqlc.SetSettingParams{Key: settingConfigDir, Value: dir})
}

// Config loads the shared fury.yaml. Without a registered directory, or
// when the file is gone, it returns the defaults.
func (s *Service) Config(ctx context.Context) (*config.Config, error) {
	dir, err := s.ConfigDir(ctx)
	if err != nil {
		return nil, err
	}
	if dir == "" {
		return config.Default(), nil
	}
	return config.Load(dir)
}

// ApplyConfig registers the repositories listed in cfg and copies its
// priority order to every repository. It writes only what changed, so
// calling it often does not wake change watchers.
func (s *Service) ApplyConfig(ctx context.Context, cfg *config.Config) error {
	repos, err := s.q.ListRepositories(ctx)
	if err != nil {
		return err
	}
	prios, err := s.q.ListPriorities(ctx)
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, r := range repos {
		known[r.RemoteUrl] = true
	}
	var missing []config.Repo
	for _, r := range cfg.Repos {
		if !known[r.RemoteURL] {
			missing = append(missing, r)
		}
	}
	current := map[int64][]string{}
	for _, p := range prios {
		current[p.RepositoryID] = append(current[p.RepositoryID], p.Value)
	}
	var stale []int64
	for _, r := range repos {
		if !slices.Equal(current[r.ID], cfg.Priorities.Values) {
			stale = append(stale, r.ID)
		}
	}
	if len(missing) == 0 && len(stale) == 0 {
		return nil
	}
	return s.tx(ctx, func(q txn) error {
		for _, r := range missing {
			row, err := q.UpsertRepository(ctx, sqlc.UpsertRepositoryParams{
				RemoteUrl: r.RemoteURL, Owner: r.Owner, Name: r.Name, CreatedAt: s.now(),
			})
			if err != nil {
				return err
			}
			stale = append(stale, row.ID)
		}
		for _, id := range stale {
			if err := setPriorities(ctx, q, id, cfg); err != nil {
				return err
			}
		}
		return nil
	})
}

// setPriorities replaces a repository's copy of the priority order.
func setPriorities(ctx context.Context, q txn, repoID int64, cfg *config.Config) error {
	if err := q.DeletePriorities(ctx, repoID); err != nil {
		return err
	}
	for i, p := range cfg.Priorities.Values {
		if err := q.InsertPriority(ctx, sqlc.InsertPriorityParams{RepositoryID: repoID, Value: p, Position: int64(i)}); err != nil {
			return err
		}
	}
	return nil
}
