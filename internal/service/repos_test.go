package service_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/service"
)

func TestReposDatabaseFailures(t *testing.T) {
	exhaust(t, "EnsureRepository", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		return f, func() error {
			_, err := f.svc.EnsureRepository(f.ctx, config.Repo{RemoteURL: "github.com/k/s", Owner: "k", Name: "s"}, f.cfg)
			return err
		}
	})

	exhaust(t, "FindRepository", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		return f, func() error {
			if _, err := f.svc.FindRepository(f.ctx, "k/r"); err != nil {
				return err
			}
			_, err := f.svc.FindRepository(f.ctx, "r")
			return err
		}
	})

	exhaust(t, "GetRepository", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		return f, func() error { _, err := f.svc.GetRepository(f.ctx, f.repo.ID); return err }
	})

	exhaust(t, "ListRepositories", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		return f, func() error { _, err := f.svc.ListRepositories(f.ctx); return err }
	})

	exhaust(t, "ConfigDir", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		return f, func() error { _, err := f.svc.Config(f.ctx); return err }
	})

	exhaust(t, "ApplyConfig", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		cfg, err := config.Parse([]byte("repos: [k/listed]\npriorities:\n  values: [p0, p1]\n"))
		require.NoError(t, err)
		return f, func() error { return f.svc.ApplyConfig(f.ctx, cfg) }
	})

	exhaust(t, "CountByRepository", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		return f, func() error { _, err := f.svc.CountByRepository(f.ctx); return err }
	})
}

func TestRepositories(t *testing.T) {
	f := newFx(t)
	_, err := f.svc.FindRepository(f.ctx, "nope")
	assert.ErrorIs(t, err, service.ErrNotFound, "unknown name")
	_, err = f.svc.EnsureRepository(f.ctx, config.Repo{RemoteURL: "github.com/o/r", Owner: "o", Name: "r"}, f.cfg)
	require.NoError(t, err)
	_, err = f.svc.FindRepository(f.ctx, "r")
	assert.ErrorContains(t, err, "ambiguous", "ambiguous")

	dir, err := f.svc.ConfigDir(f.ctx)
	require.NoError(t, err)
	assert.Empty(t, dir, "nothing registered")
	cfg, err := f.svc.Config(f.ctx)
	require.NoError(t, err, "nothing registered")
	assert.Equal(t, "medium", cfg.Priorities.Default, "nothing registered")
	require.NoError(t, f.svc.SetConfigDir(f.ctx, filepath.Join(t.TempDir(), "gone")))
	_, err = f.svc.Config(f.ctx)
	assert.NoError(t, err, "missing directory")
	dir = t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.FileName), []byte("priorities:\n  values: [p1]\n  default: p1\n"), 0o644))
	require.NoError(t, f.svc.SetConfigDir(f.ctx, dir))
	got, err := f.svc.ConfigDir(f.ctx)
	require.NoError(t, err)
	assert.Equal(t, dir, got)
	cfg, err = f.svc.Config(f.ctx)
	require.NoError(t, err, "fury.yaml: %+v", cfg)
	assert.Equal(t, "p1", cfg.Priorities.Default, "fury.yaml: %+v %v", cfg, err)
}

func TestApplyConfig(t *testing.T) {
	f := newFx(t)
	cfg, err := config.Parse([]byte("repos: [k/r, k/listed]\npriorities:\n  values: [p0, p1]\n"))
	require.NoError(t, err)
	require.NoError(t, f.svc.ApplyConfig(f.ctx, cfg))
	repos, err := f.svc.ListRepositories(f.ctx)
	require.NoError(t, err)
	require.Len(t, repos, 2, "listed repository registered: %+v", repos)
	listed, err := f.svc.FindRepository(f.ctx, "k/listed")
	require.NoError(t, err)
	// The priority order reaches every repository, listed or not.
	for _, r := range []service.Repository{f.repo, listed} {
		tk, err := f.svc.CreateTask(f.ctx, r, cfg, service.CreateTaskInput{Title: "x", Priority: "p0"}, "me")
		require.NoError(t, err)
		assert.Equal(t, "p0", tk.Priority)
	}
	// Applying the same config again writes nothing.
	f.inj.Arm(0)
	require.NoError(t, f.svc.ApplyConfig(f.ctx, cfg))
	assert.Equal(t, 2, f.inj.Count(), "only the two reads")
}
