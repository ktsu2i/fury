package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/server"
	"github.com/ktsu2i/fury/internal/service"
)

// fetcher fails for the repository "example/down".
type fetcher struct{}

func (fetcher) FetchPRs(_ context.Context, owner, name string, _ github.FetchOptions) ([]github.PR, string, error) {
	if name == "down" {
		return nil, "", errors.New("GitHub is down")
	}
	return []github.PR{{Title: owner + "/" + name + " queued", Number: 42, State: "open", InMergeQueue: true, CIState: "success", ReviewDecision: "approved", Mergeable: "mergeable"}}, "", nil
}

func TestAPI(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	require.NoError(t, exec.CommandContext(t.Context(), "git", "init", "-q", dir).Run())
	require.NoError(t, os.WriteFile(filepath.Join(dir, "fury.yaml"), []byte("repos: [example/code]\n"), 0600))
	s, err := service.Open(dir)
	require.NoError(t, err)
	srv := server.New(s, server.Options{GitHub: fetcher{}, Port: 4747})
	request := func(path, body string, code int) string {
		t.Helper()
		method := http.MethodGet
		if body != "" {
			method = http.MethodPost
		}
		r := httptest.NewRequestWithContext(t.Context(), method, "http://127.0.0.1:4747/api/"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		require.Equal(t, code, w.Code, w.Body.String())
		return w.Body.String()
	}
	request("health", "", 200)
	request("config", "", 200)
	request("tasks", "", 200)
	prs := request("prs", "", 200)
	assert.Contains(t, prs, "example/code queued")
	assert.Contains(t, prs, `"group":"queued_to_merge"`)
	assert.Contains(t, request("prs?repo=example/other", "", 200), "example/other queued")
	request("prs?repo=bad", "", 400)
	request("prs?repo=example/down", "", 502)
	request("refresh", "{}", 200)
	request("sync", "{}", 404)
	assert.NoDirExists(t, filepath.Join(dir, "tasks"))
	var task service.Task
	require.NoError(t, json.Unmarshal([]byte(request("create", `{"title":"Test","body":"- [ ] work"}`, 200)), &task))
	path := filepath.Join(dir, task.Path())
	before, err := os.ReadFile(path)
	require.NoError(t, err)
	request("refresh", "{}", 200)
	assert.Contains(t, request("tasks?q=status:inbox", "", 200), "Test")
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, before, after)
	request("edit", `{"ids":["TASK-1"],"checklist":{"index":0,"checked":true}}`, 200)
	request("edit", `{"ids":["TASK-1"],"revisions":{"TASK-1":"stale"},"title":"no"}`, 409)
	request("edit", `{"ids":["TASK-1"],"status":"done"}`, 200)
	request("undo", "{}", 200)
	assert.Contains(t, request("tasks", "", 200), "- [x] work")
	request("tasks?q=is:seen", "", 400)
	request("create", "bad", 400)
	request("edit", `{"ids":[""]}`, 409)
	request("unknown", "", 404)
	for _, host := range []string{"evil.example:4747", "localhost:4747"} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+host+"/api/undo", http.NoBody)
		r.Header.Set("Origin", "https://evil.example")
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		assert.Equal(t, http.StatusForbidden, w.Code)
	}
}
