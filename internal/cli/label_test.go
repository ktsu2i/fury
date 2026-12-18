package cli

import (
	"encoding/json"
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
