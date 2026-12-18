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
	cfg   *config.Config    // fury.yaml, loaded by config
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

// config loads the shared fury.yaml once per command and applies it to the
// database (listed repositories, priority order).
func (a *app) config(ctx context.Context) (*config.Config, error) {
	if a.cfg != nil {
		return a.cfg, nil
	}
	svc, err := a.service(ctx)
	if err != nil {
		return nil, err
	}
	cfg, err := svc.Config(ctx)
	if err != nil {
		return nil, err
	}
	if err := svc.ApplyConfig(ctx, cfg); err != nil {
		return nil, err
	}
	a.cfg = cfg
	return cfg, nil
}

// errConfigRepo is detectRepo's error in the repository holding fury.yaml.
var errConfigRepo = fmt.Errorf("%w: it holds fury.yaml", config.ErrNotRepository)

// detectRepo finds the git repository of the working directory. The
// directory holding fury.yaml is not a repository tasks are filed in, so
// inside it detectRepo reports config.ErrNotRepository too.
func (a *app) detectRepo(ctx context.Context) (config.Repo, error) {
	svc, err := a.service(ctx)
	if err != nil {
		return config.Repo{}, err
	}
	detected, err := config.DetectRepo(ctx, a.dir)
	if err != nil {
		return detected, err
	}
	dir, err := svc.ConfigDir(ctx)
	if err != nil {
		return config.Repo{}, err
	}
	if dir == detected.Root {
		return config.Repo{}, errConfigRepo
	}
	return detected, nil
}

// currentRepo resolves the repository a command acts on: --repo if given,
// else the git repository of the working directory, registering it on the
// way so that commands work without listing it in fury.yaml.
func (a *app) currentRepo(ctx context.Context) (service.Repository, *config.Config, error) {
	cfg, err := a.config(ctx)
	if err != nil {
		return service.Repository{}, nil, err
	}
	if a.repoFlag != "" {
		r, err := a.svc.FindRepository(ctx, a.repoFlag)
		return r, cfg, err
	}
	detected, err := a.detectRepo(ctx)
	if errors.Is(err, errConfigRepo) {
		return service.Repository{}, nil, errors.New("this repository holds fury.yaml, not tasks; pass --repo owner/name")
	}
	if errors.Is(err, config.ErrNotRepository) {
		return service.Repository{}, nil, errors.New("not inside a git repository; run in a repository or pass --repo owner/name")
	}
	if err != nil {
		return service.Repository{}, nil, err
	}
	r, err := a.svc.EnsureRepository(ctx, detected, cfg)
	return r, cfg, err
}

// optionalRepo is currentRepo for commands that also work across all
// repositories: outside a git repository, or in the one holding fury.yaml,
// it reports ok=false.
func (a *app) optionalRepo(ctx context.Context) (service.Repository, bool, error) {
	if a.repoFlag == "" {
		_, err := a.detectRepo(ctx)
		if errors.Is(err, config.ErrNotRepository) {
			return service.Repository{}, false, nil
		}
		if err != nil {
			return service.Repository{}, false, err
		}
	}
	r, _, err := a.currentRepo(ctx)
	return r, err == nil, err
}
