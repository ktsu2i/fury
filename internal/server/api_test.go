package server_test

import (
	"context"
	"encoding/json"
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

type fetcher struct{}

func (fetcher) FetchPRs(context.Context, string, string, github.FetchOptions) ([]github.PR, string, error) {
	return []github.PR{{Title: "TASK-1 merged", Number: 42, State: "merged", CIState: "success", ReviewDecision: "approved", Mergeable: "mergeable"}}, "", nil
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
	request("sync", "{}", 200)
	assert.Contains(t, request("prs", "", 200), "TASK-1 merged")
	assert.NoDirExists(t, filepath.Join(dir, "tasks"))
	var task service.Task
	require.NoError(t, json.Unmarshal([]byte(request("create", `{"title":"Test","body":"- [ ] work"}`, 200)), &task))
	path := filepath.Join(dir, task.Path())
	before, err := os.ReadFile(path)
	require.NoError(t, err)
	request("sync", `{"repo":"example/code"}`, 200)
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
	require.NoError(t, os.WriteFile(filepath.Join(os.Getenv("HOME"), ".fury", "cache", "prs.json"), []byte("!"), 0600))
	request("prs", "", 500)
	request("unknown", "", 404)
	for _, host := range []string{"evil.example:4747", "localhost:4747"} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+host+"/api/undo", http.NoBody)
		r.Header.Set("Origin", "https://evil.example")
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		assert.Equal(t, http.StatusForbidden, w.Code)
	}
}
