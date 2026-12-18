package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/ktsu2i/fury/internal/cli"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLabelList(t *testing.T) {
	e := newTestEnv(t)
	e.mustInit()
	out := e.mustRun("label", "list", "--json")
	var got cli.LabelList
	require.NoError(t, json.Unmarshal([]byte(out), &got), out)
	require.Equal(t, "ktsu2i/blog", got.Repository, "unexpected %+v", got)
	require.Len(t, got.Groups, 1, "unexpected %+v", got)
	require.Equal(t, "type", got.Groups[0].Name, "unexpected %+v", got)
	assert.True(t, got.Groups[0].Single, "unexpected %+v", got)
	assert.Equal(t, "medium", got.Priorities.Default, "priorities: %+v", got.Priorities)
	out = e.mustRun("label", "list")
	assert.NotEmpty(t, out, "empty text output")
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
		{name: "no labels", args: []string{"label", "list"}, out: "No labels defined", before: noConfig},
		{name: "no labels json", args: []string{"label", "list", "--json"}, out: `"groups": []`, before: noConfig},
		{name: "label outside", dir: "out", args: []string{"label", "list", "--json"}, out: `"groups"`},
	})
}

// noConfig points the commands at a directory without fury.yaml.
func noConfig(t *testing.T, e *testEnv) {
	require.NoError(t, e.svc.SetConfigDir(t.Context(), t.TempDir()))
}
