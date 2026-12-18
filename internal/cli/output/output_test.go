package output_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ktsu2i/fury/internal/cli/output"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	for args, want := range map[string]output.Format{"": output.Text, "--json": output.JSON, "--compact": output.Compact, "--md": output.MD} {
		cmd := &cobra.Command{Run: func(*cobra.Command, []string) {}}
		get := output.Flags(cmd)
		if args != "" {
			cmd.SetArgs([]string{args})
		} else {
			cmd.SetArgs([]string{})
		}
		require.NoError(t, cmd.Execute())
		assert.Equal(t, want, get(), "%q", args)
	}
}

func TestTasks(t *testing.T) {
	plain := sample()
	plain.Labels, plain.Unseen, plain.Stalled = nil, false, false
	ts := []service.Task{sample(), plain}
	for _, f := range []output.Format{output.Text, output.Compact, output.JSON, output.MD} {
		for _, showRepo := range []bool{false, true} {
			var b bytes.Buffer
			require.NoError(t, output.Tasks(&b, f, ts, showRepo))
			require.Contains(t, b.String(), "TASK-1", "%s showRepo=%v", f, showRepo)
			assert.Equal(t, (showRepo || f == output.JSON), strings.Contains(b.String(), "k/r"), "%s showRepo=%v:\n%s", f, showRepo, b.String())
		}
	}
	var b bytes.Buffer
	_ = output.Tasks(&b, output.Text, nil, false)
	assert.Contains(t, b.String(), "No matching tasks", "empty")
	got := output.CompactTask(sample(), true)
	assert.Equal(t, "TASK-1 k/r in-progress/high Fix (type:bug) [stalled]", got, "compact")
}

func TestTask(t *testing.T) {
	plain := sample()
	plain.Run.SessionURL = ""
	for _, task := range []service.Task{sample(), plain} {
		for _, f := range []output.Format{output.Text, output.Compact, output.JSON, output.MD} {
			var b bytes.Buffer
			require.NoError(t, output.Task(&b, f, task))
			assert.Contains(t, b.String(), "Fix", "%s", f)
		}
	}
	md := output.TaskMarkdown(sample())
	for _, want := range []string{"- Labels: type:bug", "- PR: [#2 pr](u) (open)", "## Notes", "(me)", "body"} {
		assert.Contains(t, md, want, "markdown")
	}
}

func TestLocalTime(t *testing.T) {
	assert.Equal(t, "-", output.LocalTime(""), "empty time")
	assert.NotEqual(t, "-", output.LocalTime("2026-12-18T00:00:00.000Z"), "stored time")
}
