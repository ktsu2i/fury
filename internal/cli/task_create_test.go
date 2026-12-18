package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ktsu2i/fury/internal/service"
)

func TestTaskCreate(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")

	out := e.mustRun("task", "create", "Show RSS dates in JST", "-l", "type:bug", "-p", "high")
	if !strings.HasPrefix(out, "TASK-1\t") {
		t.Errorf("unexpected output %q", out)
	}

	out, err := e.runIn(e.repo, `[{"title":"A","labels":["type:test"]},{"title":"B","status":"todo"}]`, "task", "create", "--stdin", "--json")
	if err != nil {
		t.Fatal(err, out)
	}
	var list []service.Task
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		t.Fatal(err, out)
	}
	if len(list) != 2 || list[0].ID != "TASK-2" || list[1].Status != "todo" || list[0].Labels[0] != "type:test" {
		t.Errorf("unexpected %+v", list)
	}

	md := filepath.Join(t.TempDir(), "task.md")
	if err := os.WriteFile(md, []byte("---\nlabels: [type:docs]\npriority: low\n---\n# Write the README\n\nDescribe the steps\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out = e.mustRun("task", "create", "--file", md, "--json")
	var one service.Task
	if err := json.Unmarshal([]byte(out), &one); err != nil {
		t.Fatal(err, out)
	}
	if one.Title != "Write the README" || one.Body != "Describe the steps\n" || one.Priority != "low" || one.Labels[0] != "type:docs" {
		t.Errorf("unexpected %+v", one)
	}

	for name, args := range map[string][]string{
		"unknown label":    {"task", "create", "x", "-l", "type:nope"},
		"two single":       {"task", "create", "x", "-l", "type:bug", "-l", "type:test"},
		"unknown priority": {"task", "create", "x", "-p", "urgent"},
		"bad status":       {"task", "create", "x", "-s", "done"},
		"no title":         {"task", "create"},
	} {
		if _, err := e.run(args...); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
