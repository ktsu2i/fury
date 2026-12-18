package service_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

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
	if _, err := f.svc.FindRepository(f.ctx, "nope"); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("unknown name: %v", err)
	}
	if _, err := f.svc.EnsureRepository(f.ctx, config.Repo{RemoteURL: "github.com/o/r", Owner: "o", Name: "r"}, f.cfg); err != nil {
		t.Fatal(err)
	}
	_, err := f.svc.FindRepository(f.ctx, "r")
	wantErr(t, "ambiguous", err, "ambiguous")

	if cfg, err := f.svc.RepoConfig(service.Repository{}); err != nil || cfg.Priorities.Default != "medium" {
		t.Errorf("no path: %v", err)
	}
	if _, err := f.svc.RepoConfig(service.Repository{Path: filepath.Join(t.TempDir(), "gone")}); err != nil {
		t.Errorf("missing checkout: %v", err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, config.FileName), []byte("priorities:\n  values: [p1]\n  default: p1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if cfg, err := f.svc.RepoConfig(service.Repository{Path: dir}); err != nil || cfg.Priorities.Default != "p1" {
		t.Errorf("fury.yaml: %+v %v", cfg, err)
	}
}
