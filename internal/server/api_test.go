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
	"github.com/ktsu2i/fury/internal/version"
)

type fetcher struct{ down *bool }

func (f fetcher) FetchPRs(context.Context) ([]github.PR, error) {
	if *f.down {
		return nil, errors.New("GitHub is down")
	}
	pr := func(repo string) github.PR {
		return github.PR{Repo: repo, Title: repo + " queued", Number: 42, InMergeQueue: true, CIState: "success", ReviewDecision: "approved", Mergeable: "mergeable"}
	}
	return []github.PR{pr("example/code"), pr("example/other")}, nil
}

func TestAPI(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	require.NoError(t, exec.CommandContext(t.Context(), "git", "init", "-q", dir).Run())
	require.NoError(t, os.WriteFile(filepath.Join(dir, "fury.yaml"), []byte("repos: [example/code]\n"), 0600))
	s, err := service.Open(dir)
	require.NoError(t, err)
	down := false
	srv := server.New(s, server.Options{GitHub: fetcher{&down}, Port: 4747})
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
	assert.JSONEq(t, `{"app":"fury","version":"`+version.Version+`","revision":"`+version.Revision+`"}`, request("health", "", 200))
	request("config", "", 200)
	assert.JSONEq(t, `{"tasks":[],"warnings":[]}`, request("tasks", "", 200))
	prs := request("prs", "", 200)
	assert.Contains(t, prs, "example/code queued")
	assert.Contains(t, prs, `"group":"in_merge_queue"`)
	assert.NotContains(t, prs, "example/other", "only fury.yaml's repositories")
	assert.Contains(t, request("prs?repo=example/other", "", 200), "example/other queued")
	request("prs?repo=bad", "", 400)
	request("refresh", "{}", 200)
	down = true
	request("prs", "", 502)
	down = false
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
	request("edit", `{"ids":["TASK-1"],"checklist":{"line":1,"checked":true}}`, 200)
	request("edit", `{"ids":["TASK-1"],"revisions":{"TASK-1":"stale"},"title":"no"}`, 409)
	request("edit", `{"ids":["TASK-1"],"status":"todo"}`, 200)
	list := request("tasks", "", 200)
	assert.Contains(t, list, `"revision"`)
	assert.NotContains(t, list, "work", "lists leave out the body")
	assert.NotContains(t, list, "notes")
	assert.Contains(t, request("tasks/TASK-1", "", 200), "- [x] work")
	request("tasks/task-1", "", 404)
	request("tasks/TASK-9", "", 404)
	request("tasks/bad", "", 400)
	request("create", `{"title":"Other","repo":"example/code"}`, 200)
	request("edit", `{"ids":["TASK-2"],"status":"done"}`, 200)
	assert.JSONEq(t, `{"":{"todo":1},"example/code":{"done":1}}`, request("counts", "", 200))
	request("tasks?q=is:seen", "", 400)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tasks", "broken.md"), []byte("broken"), 0600))
	var listing struct {
		Tasks    []service.Task
		Warnings []string
	}
	require.NoError(t, json.Unmarshal([]byte(request("tasks", "", 200)), &listing))
	assert.Len(t, listing.Tasks, 1, "closed tasks are left out")
	assert.Equal(t, []string{"tasks/broken.md: expected YAML between --- lines"}, listing.Warnings)
	require.NoError(t, os.Remove(filepath.Join(dir, "tasks", "broken.md")))
	request("create", "bad", 400)
	request("edit", `{"ids":[""]}`, 422)
	request("create", `{"title":" "}`, 422)
	request("create", `{"title":"Bad","priority":"unknown"}`, 422)
	request("edit", `{"ids":["TASK-9"],"status":"done"}`, 404)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tasks", "broken.md"), []byte("broken"), 0600))
	request("create", `{"title":"Blocked"}`, 500)
	request("unknown", "", 404)
	require.NoError(t, os.Remove(filepath.Join(dir, "tasks", "broken.md")))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "fury.yaml"), []byte("labels:\n  area:\n    values: [web]\n"), 0600))
	assert.Contains(t, request("config", "", 200), `"web"`, "fury.yaml applies without a restart")
	request("create", `{"title":"Labeled","labels":["area:web"]}`, 200)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "fury.yaml"), []byte("repos: [\n"), 0600))
	assert.Contains(t, request("config", "", 500), "fury.yaml")
	request("counts", "", 500)
	for _, host := range []string{"evil.example:4747", "localhost:4747"} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+host+"/api/refresh", http.NoBody)
		r.Header.Set("Origin", "https://evil.example")
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		assert.Equal(t, http.StatusForbidden, w.Code)
	}
}
