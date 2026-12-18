package cli

import (
	"encoding/json"
	"os/exec"
	"testing"
)

func TestLabelList(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	out := e.mustRun("label", "list", "--json")
	var got labelList
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err, out)
	}
	if got.Repository != "ktsu2i/blog" || len(got.Groups) != 1 || got.Groups[0].Name != "type" || !got.Groups[0].Single {
		t.Errorf("unexpected %+v", got)
	}
	if got.Priorities.Default != "medium" {
		t.Errorf("priorities: %+v", got.Priorities)
	}
	if out := e.mustRun("label", "list"); out == "" {
		t.Error("empty text output")
	}
}

func TestLabelDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"label", "list"}},
	})
}

func TestLabelListFormats(t *testing.T) {
	runCases(t, []cliCase{
		{name: "label md", args: []string{"label", "list", "--md"}, out: "Kind of task"},
		{name: "label compact", args: []string{"label", "list", "--compact"}, out: "type:bug\t"},
		{name: "no labels", args: []string{"label", "list"}, out: "No labels defined", before: func(t *testing.T, e *testEnv) {
			dir := t.TempDir()
			for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://github.com/k/nolabels"}} {
				if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
					t.Fatalf("%v %s", err, out)
				}
			}
			e.repo = dir
		}},
		{name: "no labels json", args: []string{"label", "list", "--json"}, out: `"groups": []`, before: func(t *testing.T, e *testEnv) {
			dir := t.TempDir()
			for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://github.com/k/nolabels"}} {
				if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
					t.Fatalf("%v %s", err, out)
				}
			}
			e.repo = dir
		}},
	})
}
