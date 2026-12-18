package service_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
)

type stubGitHub struct{ err error }

func (g stubGitHub) FetchPRs(context.Context, string, string, github.FetchOptions) ([]github.PR, string, error) {
	return []github.PR{{Title: "Example", Number: 1}}, "", g.err
}

func TestCacheFailures(t *testing.T) {
	s := repo(t, false)
	sync := func(repo string, fetchErr error) {
		t.Helper()
		_, err := s.Sync(t.Context(), stubGitHub{fetchErr}, repo)
		require.Error(t, err)
	}
	sync("invalid", nil)
	sync("gitlab.com/user/project", nil)
	sync("owner/project", os.ErrPermission)
	t.Setenv("HOME", "")
	_, err := service.PRs("", "", 0)
	require.Error(t, err)
	sync("owner/project", nil)
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".fury")
	require.NoError(t, os.WriteFile(path, nil, 0600))
	sync("owner/project", nil)
	require.NoError(t, os.Remove(path))
	dir := filepath.Join(path, "cache")
	require.NoError(t, os.MkdirAll(dir, 0700))
	lock := filepath.Join(dir, "prs.lock")
	require.NoError(t, os.Symlink(filepath.Join(home, "missing", "lock"), lock))
	sync("owner/project", nil)
	require.NoError(t, os.Remove(lock))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "prs.json"), []byte("bad"), 0600))
	sync("owner/project", nil)
}
