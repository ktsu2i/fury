package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/service"
)

func sample() service.Task {
	return service.Task{
		ID: "TASK-1", Repository: "k/r", Title: "Fix", Status: "in-progress", Priority: "high",
		Labels: []string{"type:bug"}, Unseen: true, Stalled: true, Body: "body\n",
		CreatedAt:    "2026-12-18T00:00:00.000Z",
		Notes:        []service.Note{{Body: "n1", Author: "me"}, {Body: "n2"}},
		Run:          &service.Run{ID: 1, State: "running", Agent: "claude", Branch: "b", SessionURL: "https://s"},
		PullRequests: []service.PRSummary{{Number: 2, Title: "pr", URL: "u", State: "open"}},
	}
}

func TestFlags(t *testing.T) {
	for args, want := range map[string]Format{"": Text, "--json": JSON, "--compact": Compact, "--md": MD} {
		cmd := &cobra.Command{Run: func(*cobra.Command, []string) {}}
		get := Flags(cmd)
		if args != "" {
			cmd.SetArgs([]string{args})
		} else {
			cmd.SetArgs([]string{})
		}
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		if get() != want {
			t.Errorf("%q: got %s", args, get())
		}
	}
}

func TestTasks(t *testing.T) {
	plain := sample()
	plain.Labels, plain.Unseen, plain.Stalled = nil, false, false
	ts := []service.Task{sample(), plain}
	for _, f := range []Format{Text, Compact, JSON, MD} {
		for _, showRepo := range []bool{false, true} {
			var b bytes.Buffer
			if err := Tasks(&b, f, ts, showRepo); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(b.String(), "TASK-1") || strings.Contains(b.String(), "k/r") != (showRepo || f == JSON) {
				t.Errorf("%s showRepo=%v:\n%s", f, showRepo, b.String())
			}
		}
	}
	var b bytes.Buffer
	_ = Tasks(&b, Text, nil, false)
	if !strings.Contains(b.String(), "No matching tasks") {
		t.Errorf("empty: %s", b.String())
	}
	if got := CompactTask(sample(), true); got != "TASK-1 k/r in-progress/high Fix (type:bug) [stalled]" {
		t.Errorf("compact: %s", got)
	}
}

func TestTask(t *testing.T) {
	plain := sample()
	plain.Run.SessionURL = ""
	for _, task := range []service.Task{sample(), plain} {
		for _, f := range []Format{Text, Compact, JSON, MD} {
			var b bytes.Buffer
			if err := Task(&b, f, task); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(b.String(), "Fix") {
				t.Errorf("%s:\n%s", f, b.String())
			}
		}
	}
	md := TaskMarkdown(sample())
	for _, want := range []string{"- Labels: type:bug", "- PR: [#2 pr](u) (open)", "## Notes", "(me)", "body"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q:\n%s", want, md)
		}
	}
}

func TestLocalTime(t *testing.T) {
	if LocalTime("") != "-" {
		t.Error("empty time")
	}
	if LocalTime("2026-12-18T00:00:00.000Z") == "-" {
		t.Error("stored time")
	}
}
