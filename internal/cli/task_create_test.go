package cli_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/service"
)

func TestTaskCreate(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")

	out := e.mustRun("task", "create", "Show RSS dates in JST", "-l", "type:bug", "-p", "high")
	assert.True(t, strings.HasPrefix(out, "TASK-1\t"), "unexpected output %q", out)

	out, err := e.runIn(e.repo, `[{"title":"A","labels":["type:test"]},{"title":"B","status":"todo"}]`, "task", "create", "--stdin", "--json")
	require.NoError(t, err, out)
	var list []service.Task
	require.NoError(t, json.Unmarshal([]byte(out), &list), out)
	require.Len(t, list, 2, "unexpected")
	require.Equal(t, "TASK-2", list[0].ID, "unexpected %+v", list)
	require.Equal(t, "todo", list[1].Status, "unexpected %+v", list)
	assert.Equal(t, "type:test", list[0].Labels[0], "unexpected %+v", list)

	md := filepath.Join(t.TempDir(), "task.md")
	require.NoError(t, os.WriteFile(md, []byte("---\nlabels: [type:docs]\npriority: low\n---\n# Write the README\n\nDescribe the steps\n"), 0o644))
	out = e.mustRun("task", "create", "--file", md, "--json")
	var one service.Task
	require.NoError(t, json.Unmarshal([]byte(out), &one), out)
	require.Equal(t, "Write the README", one.Title, "unexpected %+v", one)
	require.Equal(t, "Describe the steps\n", one.Body, "unexpected %+v", one)
	require.Equal(t, "low", one.Priority, "unexpected %+v", one)
	assert.Equal(t, "type:docs", one.Labels[0], "unexpected %+v", one)

	for name, args := range map[string][]string{
		"unknown label":    {"task", "create", "x", "-l", "type:nope"},
		"two single":       {"task", "create", "x", "-l", "type:bug", "-l", "type:test"},
		"unknown priority": {"task", "create", "x", "-p", "urgent"},
		"bad status":       {"task", "create", "x", "-s", "done"},
		"no title":         {"task", "create"},
	} {
		_, err := e.run(args...)
		assert.Error(t, err, "%s: expected error", name)
	}
}

func TestTaskCreateDatabaseFailures(t *testing.T) {
	exhaustCommands(t, []dbCase{
		{args: []string{"task", "create", "X", "--label", "type:bug"}},
		{args: []string{"task", "create", "--stdin"}, stdin: `[{"title":"P"},{"title":"Q"}]`},
	})
}

func TestTaskCreateInputs(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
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
	})
}
