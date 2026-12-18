package config_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ktsu2i/fury/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseRemote(t *testing.T) {
	for in, want := range map[string]string{
		"git@github.com:ktsu2i/fury.git":           "github.com/ktsu2i/fury",
		"https://github.com/ktsu2i/fury":           "github.com/ktsu2i/fury",
		"https://github.com/ktsu2i/fury.git":       "github.com/ktsu2i/fury",
		"ssh://git@github.com/ktsu2i/fury.git":     "github.com/ktsu2i/fury",
		"https://user:tok@GitHub.com/ktsu2i/fury/": "github.com/ktsu2i/fury",
		"ssh://git@example.com:2222/a/b/c.git":     "example.com/a/b/c",
	} {
		r, err := config.ParseRemote(in)
		if !assert.NoError(t, err, in) {
			continue
		}
		assert.Equal(t, want, r.RemoteURL, "%s: got %s", in, r.RemoteURL)
	}
	_, err := config.ParseRemote("nonsense")
	assert.Error(t, err, "expected error")
}

func TestDetectRepo(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "git %v: %v %s", args, err, out)
	}
	run("init", "-q")
	run("remote", "add", "origin", "git@github.com:ktsu2i/blog.git")
	sub := filepath.Join(dir, "a", "b")
	require.NoError(t, os.MkdirAll(sub, 0o755))
	r, err := config.DetectRepo(t.Context(), sub)
	require.NoError(t, err)
	assert.Equal(t, "ktsu2i/blog", r.FullName(), "got %+v", r)
	real, _ := filepath.EvalSymlinks(dir)
	assert.True(t, r.Root == real || strings.HasSuffix(r.Root, filepath.Base(dir)), "root = %s, want %s", r.Root, real)
	// Without origin the first remote is used; a remote without a URL, or
	// none at all, fails.
	run("remote", "rename", "origin", "upstream")
	r, err = config.DetectRepo(t.Context(), dir)
	require.NoError(t, err, "upstream only: %+v", r)
	assert.Equal(t, "ktsu2i/blog", r.FullName(), "upstream only: %+v %v", r, err)
	run("remote", "remove", "upstream")
	_, err = config.DetectRepo(t.Context(), dir)
	assert.Error(t, err, "no remote should fail")
	run("config", "remote.foo.fetch", "+refs/heads/*:refs/remotes/foo/*")
	_, err = config.DetectRepo(t.Context(), dir)
	assert.Error(t, err, "a remote without a URL should fail")
	_, err = config.DetectRepo(t.Context(), t.TempDir())
	assert.ErrorIs(t, err, config.ErrNotRepository, "expected ErrNotRepository")
}
