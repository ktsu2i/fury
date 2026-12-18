package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/store"
)

// app holds what commands share: output streams and lazily opened state.
type app struct {
	stdout, stderr io.Writer
	stdin          io.Reader
	dir            string // working directory used for repository detection
	repoFlag       string // --repo owner/name

	svc   *service.Service
	ownDB bool              // svc's database was opened here, so close closes it
	gh    service.PRFetcher // nil = github.New()
}

// github returns the PR fetcher (tests swap it for a fake).
func (a *app) github() service.PRFetcher {
	if a.gh == nil {
		a.gh = github.New()
	}
	return a.gh
}

func newApp(stdout, stderr io.Writer) *app {
	dir, _ := os.Getwd()
	return &app{stdout: stdout, stderr: stderr, stdin: os.Stdin, dir: dir}
}

// service opens the database on first use.
func (a *app) service(ctx context.Context) (*service.Service, error) {
	if a.svc != nil {
		return a.svc, nil
	}
	path, err := store.DefaultPath()
	if err != nil {
		return nil, err
	}
	db, err := store.Open(ctx, path)
	if err != nil {
		return nil, err
	}
	a.svc, a.ownDB = service.New(db), true
	return a.svc, nil
}

func (a *app) close() {
	if a.ownDB {
		_ = a.svc.DB().Close()
	}
}

// currentRepo resolves the repository a command acts on: --repo if given,
// else the git repository of the working directory, registering it on the
// way so that commands work without an explicit fury init.
func (a *app) currentRepo(ctx context.Context) (service.Repository, *config.Config, error) {
	svc, err := a.service(ctx)
	if err != nil {
		return service.Repository{}, nil, err
	}
	if a.repoFlag != "" {
		r, err := svc.FindRepository(ctx, a.repoFlag)
		if err != nil {
			return r, nil, err
		}
		cfg, err := a.repoConfig(r)
		return r, cfg, err
	}
	detected, err := config.DetectRepo(ctx, a.dir)
	if errors.Is(err, config.ErrNotRepository) {
		return service.Repository{}, nil, fmt.Errorf("not inside a git repository; run in a repository or pass --repo owner/name")
	}
	if err != nil {
		return service.Repository{}, nil, err
	}
	cfg, err := config.Load(detected.Root)
	if err != nil {
		return service.Repository{}, nil, err
	}
	r, err := svc.EnsureRepository(ctx, detected, cfg)
	return r, cfg, err
}

// repoConfig loads fury.yaml from the repository's last known path.
func (a *app) repoConfig(r service.Repository) (*config.Config, error) {
	return a.svc.RepoConfig(r)
}

// optionalRepo is currentRepo for commands that also work across all
// repositories: outside a git repository it reports ok=false.
func (a *app) optionalRepo(ctx context.Context) (service.Repository, bool, error) {
	if !a.inRepo(ctx) {
		return service.Repository{}, false, nil
	}
	r, _, err := a.currentRepo(ctx)
	return r, err == nil, err
}

// inRepo reports whether the command acts on one repository: --repo is
// given or the working directory is inside a git repository.
func (a *app) inRepo(ctx context.Context) bool {
	if a.repoFlag != "" {
		return true
	}
	_, err := config.DetectRepo(ctx, a.dir)
	return !errors.Is(err, config.ErrNotRepository)
}
