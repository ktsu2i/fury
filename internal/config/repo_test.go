package config

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
		r, err := ParseRemote(in)
		if err != nil {
			t.Errorf("%s: %v", in, err)
			continue
		}
		if r.RemoteURL != want {
			t.Errorf("%s: got %s, want %s", in, r.RemoteURL, want)
		}
	}
	if _, err := ParseRemote("nonsense"); err == nil {
		t.Error("expected error")
	}
}

func TestDetectRepo(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q")
	run("remote", "add", "origin", "git@github.com:ktsu2i/blog.git")
	sub := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	r, err := DetectRepo(context.Background(), sub)
	if err != nil {
		t.Fatal(err)
	}
	if r.FullName() != "ktsu2i/blog" {
		t.Errorf("got %+v", r)
	}
	real, _ := filepath.EvalSymlinks(dir)
	if r.Root != real && !strings.HasSuffix(r.Root, filepath.Base(dir)) {
		t.Errorf("root = %s, want %s", r.Root, real)
	}
	// Without origin the first remote is used; a remote without a URL, or
	// none at all, fails.
	run("remote", "rename", "origin", "upstream")
	if r, err := DetectRepo(context.Background(), dir); err != nil || r.FullName() != "ktsu2i/blog" {
		t.Errorf("upstream only: %+v %v", r, err)
	}
	run("remote", "remove", "upstream")
	if _, err := DetectRepo(context.Background(), dir); err == nil {
		t.Error("no remote should fail")
	}
	run("config", "remote.foo.fetch", "+refs/heads/*:refs/remotes/foo/*")
	if _, err := DetectRepo(context.Background(), dir); err == nil {
		t.Error("a remote without a URL should fail")
	}
	if _, err := DetectRepo(context.Background(), t.TempDir()); !errors.Is(err, ErrNotRepository) {
		t.Errorf("expected ErrNotRepository, got %v", err)
	}
}
