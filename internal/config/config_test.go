package config

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	c, err := Parse([]byte(`
labels:
  type:
    description: Kind
    single: true
    values:
      - bug
      - name: feature
        description: New feature
  area:
    values: [auth, api]
priorities:
  values: [p0, p1, p2]
  default: p1
views:
  - name: Bugs
    query: type:bug status:todo
pr_sync:
  interval: 2m
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Labels) != 2 || c.Labels[0].Name != "type" || c.Labels[1].Name != "area" {
		t.Fatalf("labels order not kept: %+v", c.Labels)
	}
	if !c.Labels[0].Single || c.Labels[0].Values[1].Description != "New feature" {
		t.Errorf("label group parsed wrong: %+v", c.Labels[0])
	}
	if c.Priorities.Default != "p1" || c.PRSync.Interval != 2*time.Minute {
		t.Errorf("got %+v %v", c.Priorities, c.PRSync.Interval)
	}
	if err := c.CheckLabel("type", "bug"); err != nil {
		t.Error(err)
	}
	if err := c.CheckLabel("type", "nope"); err == nil {
		t.Error("undefined label should fail")
	}
}

func TestParseDefaults(t *testing.T) {
	c, err := Parse([]byte(""))
	if err != nil {
		t.Fatal(err)
	}
	if c.Priorities.Default != "medium" || c.PRSync.Interval != DefaultPRSyncInterval {
		t.Errorf("defaults wrong: %+v", c)
	}
}

func TestParseErrors(t *testing.T) {
	for name, src := range map[string]string{
		"interval":    "pr_sync:\n  interval: 10m\n",
		"default":     "priorities:\n  values: [a, b]\n  default: c\n",
		"label name":  "labels:\n  Type:\n    values: [bug]\n",
		"empty group": "labels:\n  type:\n    values: []\n",
		"unknown key": "colour: red\n",
		"view":        "views:\n  - name: x\n",
	} {
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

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
	if _, err := DetectRepo(context.Background(), t.TempDir()); !errors.Is(err, ErrNotRepository) {
		t.Errorf("expected ErrNotRepository, got %v", err)
	}
}

func TestInitTemplateParses(t *testing.T) {
	c, err := Parse([]byte(InitTemplate))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Labels) != 1 || len(c.Views) != 1 {
		t.Errorf("unexpected template config: %+v", c)
	}
}
