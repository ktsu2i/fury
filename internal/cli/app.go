package cli

import (
	"context"
	"io"
	"os"

	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/store"
)

// app holds what commands share: output streams and lazily opened state.
type app struct {
	stdout, stderr io.Writer
	stdin          io.Reader
	dir            string // working directory used for repository detection
	repoFlag       string // --repo owner/name

	svc *service.Service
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
	a.svc = service.New(db)
	return a.svc, nil
}

func (a *app) close() {
	if a.svc != nil {
		_ = a.svc.DB().Close()
	}
}
