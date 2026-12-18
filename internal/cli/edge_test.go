package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/service"
)

// cliCase runs one command against a fresh faultEnv.
type cliCase struct {
	name   string
	dir    string // "" runs in the repository; "out" outside any repository
	args   []string
	stdin  io.Reader
	env    map[string]string
	noSvc  bool // the command opens $FURY_DB itself
	err    string
	out    string
	before func(t *testing.T, e *testEnv)
}

func runCases(t *testing.T, cases []cliCase) {
	t.Helper()
	repo := seededRepo(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			e, _ := faultEnv(t, repo)
			if c.noSvc {
				e.svc = nil
			}
			if c.before != nil {
				c.before(t, e)
			}
			dir := e.repo
			if c.dir == "out" {
				dir = t.TempDir()
			} else if c.dir != "" {
				dir = c.dir
			}
			stdin := c.stdin
			if stdin == nil {
				stdin = strings.NewReader("")
			}
			out, err := e.runWith(dir, stdin, c.args...)
			switch {
			case c.err == "" && err != nil:
				t.Fatalf("fury %v: %v\n%s", c.args, err, out)
			case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
				t.Fatalf("fury %v: got %v, want an error containing %q\n%s", c.args, err, c.err, out)
			case !strings.Contains(out, c.out):
				t.Fatalf("fury %v: output lacks %q:\n%s", c.args, c.out, out)
			}
		})
	}
}

// brokenDB is a $FURY_DB that cannot be opened.
func brokenDB(t *testing.T) map[string]string {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return map[string]string{"FURY_DB": filepath.Join(file, "fury.db")}
}

func TestCommandsWithoutDatabase(t *testing.T) {
	db := brokenDB(t)
	var cases []cliCase
	for _, args := range [][]string{
		{"init"}, {"label", "list"}, {"task", "view", "TASK-1"}, {"task", "list"}, {"task", "claim", "--next"},
		{"task", "edit", "TASK-1", "--title", "x"}, {"task", "append", "TASK-1", "x"}, {"task", "approve", "TASK-1"},
		{"task", "dismiss", "TASK-1"}, {"task", "seen", "TASK-1"}, {"task", "search", "x"}, {"run", "update", "1", "--extend", "1h"},
		{"run", "finish", "1"}, {"run", "list"}, {"pr", "sync"}, {"pr", "list"}, {"browser", "--port", "0", "--no-open"},
	} {
		cases = append(cases, cliCase{name: strings.Join(args, " "), args: args, env: db, noSvc: true, err: "database directory"})
	}
	cases = append(cases, cliCase{
		name: "no home", args: []string{"task", "list"}, noSvc: true, err: "home directory",
		env: map[string]string{"FURY_DB": "", "FURY_HOME": "", "HOME": ""},
	})
	runCases(t, cases)
}

func TestRepositoryResolution(t *testing.T) {
	noRemote := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", noRemote).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	broken := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://github.com/ktsu2i/blog"}} {
		if out, err := exec.Command("git", append([]string{"-C", broken}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(broken, config.FileName), []byte("bogus: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runCases(t, []cliCase{
		{name: "--repo", dir: "out", args: []string{"--repo", "ktsu2i/blog", "label", "list"}, out: "type:bug"},
		{name: "--repo list", dir: "out", args: []string{"--repo", "ktsu2i/blog", "task", "list"}, out: "TASK-1"},
		{name: "--repo unknown", dir: "out", args: []string{"--repo", "nope/nope", "label", "list"}, err: "not found"},
		{name: "outside", dir: "out", args: []string{"label", "list"}, err: "not inside a git repository"},
		{name: "no remote", dir: noRemote, args: []string{"label", "list"}, err: "no git remote"},
		{name: "broken fury.yaml", dir: broken, args: []string{"label", "list"}, err: "bogus"},
		{name: "init without remote", dir: noRemote, args: []string{"init"}, err: "no git remote"},
		{name: "init broken fury.yaml", dir: broken, args: []string{"init"}, err: "bogus"},
		{name: "init unwritable", args: []string{"init", "--force"}, err: "write fury.yaml", before: func(t *testing.T, e *testEnv) {
			dir := t.TempDir()
			for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://github.com/k/x"}} {
				if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
					t.Fatalf("%v %s", err, out)
				}
			}
			if err := os.Mkdir(filepath.Join(dir, config.FileName), 0o755); err != nil {
				t.Fatal(err)
			}
			e.repo = dir
		}},
		{name: "agent-guide outside", dir: "out", args: []string{"agent-guide"}, out: "outside a repository"},
		{name: "agent-guide broken", dir: broken, args: []string{"agent-guide"}, err: "bogus"},
		{name: "root help", args: []string{}, out: "Usage:"},
	})
}

func TestOutputFormats(t *testing.T) {
	expired := func(t *testing.T, e *testEnv) {
		if _, err := e.svc.Claim(context.Background(), service.ClaimOptions{TaskID: 2, Agent: "claude", Lease: time.Nanosecond}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Millisecond)
		if _, err := e.svc.FinishRun(context.Background(), 1, "", "claude"); err != nil {
			t.Fatal(err)
		}
	}
	noLabels := func(t *testing.T, e *testEnv) {
		dir := t.TempDir()
		for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://github.com/k/nolabels"}} {
			if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
		}
		e.repo = dir
	}
	runCases(t, []cliCase{
		{name: "label md", args: []string{"label", "list", "--md"}, out: "Kind of task"},
		{name: "label compact", args: []string{"label", "list", "--compact"}, out: "type:bug\t"},
		{name: "no labels", args: []string{"label", "list"}, out: "No labels defined", before: noLabels},
		{name: "no labels json", args: []string{"label", "list", "--json"}, out: `"groups": []`, before: noLabels},
		{name: "pr sync json error", args: []string{"pr", "sync", "--json"}, out: "[]", err: "offline", before: func(t *testing.T, e *testEnv) {
			e.gh.err = errors.New("offline")
		}},
		{name: "pr list json", args: []string{"pr", "list", "--json"}, out: `"number": 7`},
		{name: "pr list compact all", args: []string{"pr", "list", "--compact", "-A"}, out: "ktsu2i/blog #7"},
		{name: "pr list md outside", dir: "out", args: []string{"pr", "list", "--md"}, out: "## Needs my review"},
		{name: "pr list text outside", dir: "out", args: []string{"pr", "list"}, out: "ktsu2i/blog#7"},
		{name: "pr list none", args: []string{"pr", "list", "--ready"}, out: "No matching pull requests"},
		{name: "pr list review decision", args: []string{"pr", "list", "--compact"}, out: "review=approved", before: func(t *testing.T, e *testEnv) {
			if _, err := e.svc.DB().Exec(`UPDATE pull_requests SET review_decision = 'approved'`); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "pr list bad group", args: []string{"pr", "list", "--group", "x"}, err: "unknown PR group"},
		{name: "pr link bad number", args: []string{"pr", "link", "x", "TASK-1"}, err: "invalid PR number"},
		{name: "pr link bad task", args: []string{"pr", "link", "7", "x"}, err: "invalid task id"},
		{name: "pr link two tasks", args: []string{"pr", "link", "7", "1,2"}, err: "one task id"},
		{name: "run update md", args: []string{"run", "update", "TASK-3", "--extend", "1h", "--md"}, out: "run=1 TASK-3"},
		{name: "run update nothing", args: []string{"run", "update", "TASK-3"}, err: "--session-url"},
		{name: "run list json", args: []string{"run", "list", "--json"}, out: `"agent": "claude"`},
		{name: "run list none", args: []string{"run", "list", "--active"}, out: "No Runs", before: func(t *testing.T, e *testEnv) {
			if _, err := e.svc.FinishRun(context.Background(), 1, "", "claude"); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "run list compact expired", args: []string{"run", "list", "--compact"}, out: "[expired]", before: func(t *testing.T, e *testEnv) {
			if _, err := e.svc.Claim(context.Background(), service.ClaimOptions{TaskID: 2, Agent: "claude", Lease: time.Nanosecond}); err != nil {
				t.Fatal(err)
			}
			time.Sleep(time.Millisecond)
		}},
		{name: "run list text expired", args: []string{"run", "list"}, out: "(expired)", before: func(t *testing.T, e *testEnv) {
			if _, err := e.svc.Claim(context.Background(), service.ClaimOptions{TaskID: 2, Agent: "claude", Lease: time.Nanosecond}); err != nil {
				t.Fatal(err)
			}
			time.Sleep(time.Millisecond)
		}},
		{name: "run list finished", args: []string{"run", "list"}, out: "finished", before: expired},
		{name: "claim bad id", args: []string{"task", "claim", "x"}, err: "invalid task id"},
		{name: "claim md", args: []string{"task", "claim", "TASK-2", "--md"}, out: "- Branch: fury/TASK-2-b"},
		{name: "approve json", args: []string{"task", "approve", "TASK-1", "--json"}, out: `"status": "todo"`},
		{name: "approve bad id", args: []string{"task", "approve", "x"}, err: "invalid task id"},
		{name: "dismiss bad id", args: []string{"task", "dismiss", "x"}, err: "invalid task id"},
		{name: "seen nothing", args: []string{"task", "seen"}, err: "pass task ids or -q"},
		{name: "seen bad id", args: []string{"task", "seen", "x"}, err: "invalid task id"},
		{name: "unseen", args: []string{"task", "seen", "TASK-1", "--unseen"}, out: "as unseen"},
		{name: "view bad id", args: []string{"task", "view", "x"}, err: "invalid task id"},
		{name: "list bad sort", args: []string{"task", "list", "--sort", "x"}, err: "unknown --sort"},
		{name: "list bad status", args: []string{"task", "list", "--status", "x"}, err: "unknown status"},
		{name: "search outside", dir: "out", args: []string{"task", "search", "A"}, out: "ktsu2i/blog"},
		{name: "actor fallback", args: []string{"task", "append", "TASK-1", "n", "--json"}, out: `"author": "human"`,
			env: map[string]string{"FURY_ACTOR": "", "USER": ""}},
	})
}

func TestInputs(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	body := write("body.md", "the body\n")
	unclosed := write("unclosed.md", "---\ntitle: x\n")
	badFront := write("bad.md", "---\ncolour: red\n---\n")
	blank := write("blank.md", "\n\n# Heading title\n\ntext\n")
	missing := filepath.Join(dir, "missing.md")
	fail := iotest.ErrReader(errors.New("read failed"))
	runCases(t, []cliCase{
		{name: "stdin and file", args: []string{"task", "create", "--stdin", "--file", body}, err: "cannot be used together"},
		{name: "stdin read", args: []string{"task", "create", "--stdin"}, stdin: fail, err: "read failed"},
		{name: "bad array", args: []string{"task", "create", "--stdin"}, stdin: strings.NewReader(`[{"x":1}]`), err: "parse JSON"},
		{name: "empty array", args: []string{"task", "create", "--stdin"}, stdin: strings.NewReader(`[]`), err: "empty array"},
		{name: "bad object", args: []string{"task", "create", "--stdin"}, stdin: strings.NewReader(`{`), err: "parse JSON"},
		{name: "one object", args: []string{"task", "create", "--stdin", "Title from args"}, stdin: strings.NewReader(`{"body":"b"}`), out: "Title from args"},
		{name: "array fails midway", args: []string{"task", "create", "--stdin"}, stdin: strings.NewReader(`[{"title":"ok"},{"title":""}]`), err: "created 1 of 2"},
		{name: "missing file", args: []string{"task", "create", "--file", missing}, err: "no such file"},
		{name: "unclosed front matter", args: []string{"task", "create", "--file", unclosed}, err: "not closed"},
		{name: "bad front matter", args: []string{"task", "create", "--file", badFront}, err: "front matter"},
		{name: "heading after blank lines", args: []string{"task", "create", "--file", blank}, out: "Heading title"},
		{name: "body file", args: []string{"task", "create", "T", "--body-file", body, "--json"}, out: "the body"},
		{name: "body from stdin", args: []string{"task", "create", "T", "--body-file", "-", "--json"}, stdin: strings.NewReader("piped"), out: "piped"},
		{name: "body file missing", args: []string{"task", "create", "T", "--body-file", missing}, err: "no such file"},
		{name: "edit bad id", args: []string{"task", "edit", "x"}, err: "invalid task id"},
		{name: "edit body", args: []string{"task", "edit", "TASK-1", "--body", "new", "--json"}, out: `"body": "new"`},
		{name: "edit body file", args: []string{"task", "edit", "TASK-1", "--body-file", body}, out: "Updated TASK-1"},
		{name: "edit body file missing", args: []string{"task", "edit", "TASK-1", "--body-file", missing}, err: "no such file"},
		{name: "append bad id", args: []string{"task", "append", "x", "n"}, err: "invalid task id"},
		{name: "append body file", args: []string{"task", "append", "TASK-1", "--body-file", body}, out: "Appended"},
		{name: "append body file missing", args: []string{"task", "append", "TASK-1", "--body-file", missing}, err: "no such file"},
		{name: "append stdin read", args: []string{"task", "append", "TASK-1", "-"}, stdin: fail, err: "read failed"},
	})
}

// fakeEditor writes a script that replaces the edited file with content.
func fakeEditor(t *testing.T, content string) string {
	t.Helper()
	src := filepath.Join(t.TempDir(), "edited.md")
	if err := os.WriteFile(src, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return "cp " + src
}

func TestEditor(t *testing.T) {
	// A fake vi for the case where neither $VISUAL nor $EDITOR is set.
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "vi"), []byte("#!/bin/sh\nprintf -- '---\\ntitle: From vi\\n---\\n' > \"$1\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = devNull.Close() })
	edit := []string{"task", "edit", "TASK-1"}
	editor := func(cmd string) map[string]string { return map[string]string{"VISUAL": "", "EDITOR": cmd} }
	runCases(t, []cliCase{
		{name: "visual", args: edit, env: map[string]string{"VISUAL": fakeEditor(t, "---\ntitle: New\npriority: high\nlabels: [type:test]\n---\nbody\n")}, out: "Updated TASK-1"},
		{name: "no labels", args: append(edit, "--json"), env: editor(fakeEditor(t, "---\ntitle: New\n---\n")), out: `"labels": []`},
		{name: "unchanged", args: edit, env: editor(fakeEditor(t, "---\ntitle: A\nlabels: [type:bug]\n---\n- [ ] x\n")), out: "nothing changed"},
		{name: "vi", args: edit, env: map[string]string{"VISUAL": "", "EDITOR": "", "PATH": bin + ":" + os.Getenv("PATH")}, out: "Updated", stdin: devNull},
		{name: "status", args: edit, env: editor(fakeEditor(t, "---\ntitle: A\nstatus: done\n---\n")), err: "status cannot be changed"},
		{name: "unparsable", args: edit, env: editor(fakeEditor(t, "---\ntitle: A\n")), err: "not closed"},
		{name: "editor fails", args: edit, env: editor("false"), err: `editor "false"`},
		{name: "file removed", args: edit, env: editor("rm"), err: "no such file"},
		{name: "emptied", args: edit, env: editor("cp " + os.DevNull), err: "empty"},
		{name: "no temp dir", args: edit, env: map[string]string{"VISUAL": "true", "TMPDIR": filepath.Join(bin, "missing")}, err: "missing"},
	})

	t.Run("temp file not writable", func(t *testing.T) {
		ro := filepath.Join(t.TempDir(), "ro.md")
		if err := os.WriteFile(ro, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		createTemp = func(string, string) (*os.File, error) { return os.Open(ro) }
		t.Cleanup(func() { createTemp = os.CreateTemp })
		if _, err := editInEditor(&app{stdin: strings.NewReader("")}, "x"); err == nil {
			t.Error("a temp file that cannot be written should fail")
		}
	})
}

func TestGitHubClientDefault(t *testing.T) {
	if (&app{}).github() == nil {
		t.Error("no default GitHub client")
	}
}
