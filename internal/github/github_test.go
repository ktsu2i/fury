package github_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/github"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const page1 = `{"data":{"viewer":{"login":"ktsu2i"},"repository":{"pullRequests":{
 "pageInfo":{"hasNextPage":true,"endCursor":"c1"},
 "nodes":[{"number":31,"title":"Fix token","url":"https://github.com/k/b/pull/31","body":"Task-ID: TASK-142",
  "author":{"login":"claude"},"headRefName":"fury/TASK-142-fix","headRefOid":"abc","state":"OPEN","isDraft":false,
  "reviewDecision":"REVIEW_REQUIRED","mergeable":"MERGEABLE","additions":10,"deletions":2,
  "createdAt":"2026-12-18T01:00:00Z","updatedAt":"2026-12-18T03:00:00Z",
  "reviewRequests":{"nodes":[{"requestedReviewer":{"login":"ktsu2i"}}]},
  "commits":{"nodes":[{"commit":{"message":"fix","statusCheckRollup":{"state":"FAILURE"}}}]}}]}}}}`

const page2 = `{"data":{"viewer":{"login":"ktsu2i"},"repository":{"pullRequests":{
 "pageInfo":{"hasNextPage":false,"endCursor":"c2"},
 "nodes":[{"number":30,"title":"Old","url":"u","body":"","author":null,"headRefName":"x","headRefOid":"d",
  "state":"MERGED","isDraft":false,"reviewDecision":null,"mergeable":"UNKNOWN","additions":1,"deletions":1,
  "createdAt":"2026-12-01T01:00:00Z","updatedAt":"2026-12-02T03:00:00Z",
  "reviewRequests":{"nodes":[]},"commits":{"nodes":[]}}]}}}}`

func TestFetchPRs(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "bearer tok", r.Header.Get("Authorization"), "auth header")
		b, _ := io.ReadAll(r.Body)
		var req struct{ Variables map[string]any }
		_ = json.Unmarshal(b, &req)
		calls++
		if req.Variables["cursor"] == "c1" {
			_, _ = io.WriteString(w, page2)
			return
		}
		_, _ = io.WriteString(w, page1)
	}))
	defer srv.Close()
	c := &github.Client{Endpoint: srv.URL, HTTP: srv.Client(), Token: func(context.Context) (string, error) { return "tok", nil }}

	prs, viewer, err := c.FetchPRs(t.Context(), "k", "b", github.FetchOptions{})
	require.NoError(t, err)
	require.Equal(t, "ktsu2i", viewer, "got %d PRs, viewer %q, calls %d", len(prs), viewer, calls)
	require.Len(t, prs, 2, "got %d PRs, viewer %q, calls %d", len(prs), viewer, calls)
	require.Equal(t, 2, calls, "got %d PRs, viewer %q, calls", len(prs), viewer)
	p := prs[0]
	require.Equal(t, "open", p.State, "converted: %+v", p)
	require.Equal(t, "failure", p.CIState, "converted: %+v", p)
	require.Equal(t, "review_required", p.ReviewDecision, "converted: %+v", p)
	require.True(t, p.ReviewRequested, "converted: %+v", p)
	require.Equal(t, "mergeable", p.Mergeable, "converted: %+v", p)
	require.Equal(t, "claude", p.Author, "converted: %+v", p)
	assert.Equal(t, "fix", p.CommitMessages[0], "converted: %+v", p)
	require.Equal(t, "merged", prs[1].State, "second: %+v", prs[1])
	require.Equal(t, "none", prs[1].CIState, "second: %+v", prs[1])
	assert.Empty(t, prs[1].ReviewDecision, "second: %+v", prs[1])

	calls = 0
	prs, _, err = c.FetchPRs(t.Context(), "k", "b", github.FetchOptions{Since: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)})
	require.NoError(t, err, "since: %d PRs, %d calls,", len(prs), calls)
	require.Len(t, prs, 1, "since: %d PRs, %d calls, %v", len(prs), calls, err)
	assert.Equal(t, 2, calls, "since: %d PRs, %d calls, %v", len(prs), calls, err)
}

func TestFetchErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"data":{"viewer":{"login":"x"},"repository":null},"errors":[{"message":"Could not resolve"}]}`)
	}))
	defer srv.Close()
	c := &github.Client{Endpoint: srv.URL, HTTP: srv.Client(), Token: func(context.Context) (string, error) { return "tok", nil }}
	_, _, err := c.FetchPRs(t.Context(), "k", "b", github.FetchOptions{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Could not resolve", "got %v", err)
}

func TestNew(t *testing.T) {
	c := github.New()
	require.Equal(t, "https://api.github.com/graphql", c.Endpoint, "got %+v", c)
	assert.NotNil(t, c.Token, "got %+v", c)
}

func TestToken(t *testing.T) {
	ctx := t.Context()
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "env")
	tok, err := github.GHToken(ctx)
	require.Equal(t, "env", tok, "GHToken: %q %v", tok, err)
	assert.NoError(t, err, "GHToken: %q", tok)
	t.Setenv("GITHUB_TOKEN", "")
	cmd := *github.GHTokenCmd
	t.Cleanup(func() { *github.GHTokenCmd = cmd })
	for _, c := range []struct {
		cmd  []string
		want string
		ok   bool
	}{
		{[]string{"echo", " gh "}, "gh", true},
		{[]string{"true"}, "", false},
		{[]string{"false"}, "", false},
	} {
		*github.GHTokenCmd = c.cmd
		tok, err := github.LookupToken(ctx)
		require.Equal(t, c.want, tok, "%v: %q %v", c.cmd, tok, err)
		assert.Equal(t, c.ok, (err == nil), "%v: %q %v", c.cmd, tok, err)
	}
}

func TestFetchFailures(t *testing.T) {
	ctx := t.Context()
	tok := func(context.Context) (string, error) { return "tok", nil }
	serve := func(status int, body string) *httptest.Server {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		}))
		t.Cleanup(srv.Close)
		return srv
	}
	cases := map[string]*github.Client{
		"token":    {Endpoint: "http://x", HTTP: http.DefaultClient, Token: func(context.Context) (string, error) { return "", io.EOF }},
		"endpoint": {Endpoint: "://bad", HTTP: http.DefaultClient, Token: tok},
		"status":   {Endpoint: serve(500, "").URL, HTTP: http.DefaultClient, Token: tok},
		"decode":   {Endpoint: serve(200, "{").URL, HTTP: http.DefaultClient, Token: tok},
		"missing":  {Endpoint: serve(200, `{"data":{"repository":null}}`).URL, HTTP: http.DefaultClient, Token: tok},
	}
	down := serve(200, "")
	down.Close()
	cases["network"] = &github.Client{Endpoint: down.URL, HTTP: http.DefaultClient, Token: tok}
	for name, c := range cases {
		_, _, err := c.FetchPRs(ctx, "k", "b", github.FetchOptions{})
		assert.Error(t, err, "%s: expected an error", name)
	}
}

func TestFetchMaxAndCIStates(t *testing.T) {
	node := func(n int, state string) string {
		return `{"number":` + string(rune('0'+n)) + `,"state":"OPEN","mergeable":"MERGEABLE","createdAt":"2026-12-18T01:00:00Z","updatedAt":"2026-12-18T01:00:00Z",
"commits":{"nodes":[{"commit":{"message":"m","statusCheckRollup":{"state":"` + state + `"}}}]}}`
	}
	body := `{"data":{"viewer":{"login":"v"},"repository":{"pullRequests":{"pageInfo":{"hasNextPage":true},"nodes":[` +
		node(1, "SUCCESS") + `,` + node(2, "PENDING") + `,` + node(3, "ERROR") + `]}}}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, body) }))
	defer srv.Close()
	c := &github.Client{Endpoint: srv.URL, HTTP: srv.Client(), Token: func(context.Context) (string, error) { return "tok", nil }}
	prs, _, err := c.FetchPRs(t.Context(), "k", "b", github.FetchOptions{Max: 2})
	require.NoError(t, err, "got %+v", prs)
	require.Len(t, prs, 2, "got %+v %v", prs, err)
	require.Equal(t, "success", prs[0].CIState, "got %+v %v", prs, err)
	assert.Equal(t, "pending", prs[1].CIState, "got %+v %v", prs, err)
}
