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

	cfg, err := f.svc.RepoConfig(service.Repository{})
	require.NoError(t, err, "no path")
	assert.Equal(t, "medium", cfg.Priorities.Default, "no path: %v", err)
	_, err = f.svc.RepoConfig(service.Repository{Path: filepath.Join(t.TempDir(), "gone")})
	assert.NoError(t, err, "missing checkout")
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.FileName), []byte("priorities:\n  values: [p1]\n  default: p1\n"), 0o644))
	cfg, err = f.svc.RepoConfig(service.Repository{Path: dir})
	require.NoError(t, err, "fury.yaml: %+v", cfg)
	assert.Equal(t, "p1", cfg.Priorities.Default, "fury.yaml: %+v %v", cfg, err)
}
