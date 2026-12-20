package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ktsu2i/fury/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	c, err := config.Parse([]byte(`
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
git:
  auto_commit: true
`))
	require.NoError(t, err)
	require.Len(t, c.Labels, 2, "labels order not kept")
	require.Equal(t, "type", c.Labels[0].Name, "labels order not kept: %+v", c.Labels)
	require.Equal(t, "area", c.Labels[1].Name, "labels order not kept: %+v", c.Labels)
	require.True(t, c.Labels[0].Single, "label group parsed wrong: %+v", c.Labels[0])
	assert.Equal(t, "New feature", c.Labels[0].Values[1].Description, "label group parsed wrong: %+v", c.Labels[0])
	require.Equal(t, "p1", c.Priorities.Default, "got %+v %v", c.Priorities, c.Git.AutoCommit)
	assert.True(t, c.Git.AutoCommit, "got %+v", c.Priorities)
	assert.NoError(t, c.CheckLabel("type", "bug"))
	err = c.CheckLabel("type", "nope")
	assert.Error(t, err, "undefined label should fail")
}

func TestParseRepos(t *testing.T) {
	c, err := config.Parse([]byte("repos:\n  - ktsu2i/blog\n  - git@github.com:ktsu2i/fury.git\n"))
	require.NoError(t, err)
	require.Len(t, c.Repos, 2)
	assert.Equal(t, "github.com/ktsu2i/blog", c.Repos[0].RemoteURL)
	assert.Equal(t, "ktsu2i/fury", c.Repos[1].FullName())
}

func TestParseDefaults(t *testing.T) {
	c, err := config.Parse([]byte(""))
	require.NoError(t, err)
	require.Equal(t, "medium", c.Priorities.Default, "defaults wrong: %+v", c)
	assert.False(t, c.Git.AutoCommit, "defaults wrong: %+v", c)
}

func TestParseErrors(t *testing.T) {
	for name, src := range map[string]string{
		"default":     "priorities:\n  values: [a, b]\n  default: c\n",
		"label name":  "labels:\n  Type:\n    values: [bug]\n",
		"empty group": "labels:\n  type:\n    values: []\n",
		"unknown key": "colour: red\n",
		"view":        "views:\n  - name: x\n",
		"view name":   "views:\n  - query: is:open\n",
		"view query":  "views:\n  - name: x\n    query: is:nope\n",
		"group key":   "labels:\n  1:\n    values: [bug]\n",
		"group field": "labels:\n  type:\n    colour: red\n",
		"value key":   "labels:\n  type:\n    values:\n      - name: bug\n        colour: red\n",
		"value type":  "labels:\n  type:\n    values: [[bug]]\n",
		"bad value":   "labels:\n  type:\n    values: [Bug, bug, bug]\n",
		"dup group":   "labels:\n  type:\n    values: [bug]\n  type:\n    values: [bug]\n",
		"priorities":  "priorities:\n  values: [P1, p2, p2]\n",
		"bad repo":    "repos: [blog]\n",
		"dup repo":    "repos: [k/blog, https://github.com/k/blog]\n",
	} {
		_, err := config.Parse([]byte(src))
		assert.Error(t, err, "%s: expected error", name)
	}
}

func TestValidateEmptyPriorities(t *testing.T) {
	c := config.Default()
	c.Priorities.Values = nil
	err := c.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "must not be empty", "got %v", err)
	assert.False(t, c.HasPriority("medium"), "no priorities are defined")
	c = config.Default()
	g := config.LabelGroup{Name: "type", Values: []config.LabelValue{{Name: "bug"}}}
	c.Labels = []config.LabelGroup{g, g}
	err = c.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate group", "got %v", err)
}

func TestValidateReservedGroup(t *testing.T) {
	for _, name := range []string{"status", "priority", "repo", "is", "id", "sort", "created", "updated"} {
		_, err := config.Parse([]byte("labels:\n  " + name + ":\n    values: [x]\n"))
		require.Error(t, err, name)
		assert.Contains(t, err.Error(), "reserved as a query key", "%s: got %v", name, err)
	}
}

func TestPriorityDefaultsToMiddle(t *testing.T) {
	c, err := config.Parse([]byte("priorities:\n  values: [p0, p1, p2]\n"))
	require.NoError(t, err, "got %+v", c)
	assert.Equal(t, "p1", c.Priorities.Default, "got %+v %v", c, err)
	err = c.CheckLabel("type", "bug")
	assert.Error(t, err, "an undefined group should fail")
}

func TestLoad(t *testing.T) {
	c, err := config.Load(t.TempDir())
	require.NoError(t, err, "missing file")
	assert.Equal(t, "medium", c.Priorities.Default, "missing file: %v", err)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.FileName), []byte("template: x\n"), 0o644))
	c, err = config.Load(dir)
	require.NoError(t, err, "fury.yaml: %+v", c)
	require.Equal(t, "x", c.Template, "fury.yaml: %+v %v", c, err)
	assert.True(t, c.HasPriority("low"), "fury.yaml: %+v %v", c, err)
	dir = t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, config.FileName), 0o755))
	_, err = config.Load(dir)
	assert.Error(t, err, "an unreadable fury.yaml should fail")
}
