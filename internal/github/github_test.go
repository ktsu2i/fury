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

const page1 = `{"data":{"search":{
 "pageInfo":{"hasNextPage":true,"endCursor":"c1"},
 "nodes":[{"number":31,"title":"Fix token","body":"Fixes **it**","url":"https://github.com/k/b/pull/31","repository":{"nameWithOwner":"k/b"},
  "createdAt":"2026-12-01T09:00:00Z","updatedAt":"2026-12-18T01:00:00Z",
  "isDraft":false,"isInMergeQueue":true,"reviewDecision":"REVIEW_REQUIRED","mergeable":"MERGEABLE",
  "commits":{"nodes":[{"commit":{"statusCheckRollup":{"state":"FAILURE"}}}]}}]}}}`

const page2 = `{"data":{"search":{
 "pageInfo":{"hasNextPage":false,"endCursor":"c2"},
 "nodes":[{"number":30,"title":"Old","url":"u","repository":{"nameWithOwner":"k/c"},
  "isDraft":true,"reviewDecision":null,"mergeable":"UNKNOWN","commits":{"nodes":[]}}]}}}`

func TestFetchPRs(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "bearer tok", r.Header.Get("Authorization"), "auth header")
		b, _ := io.ReadAll(r.Body)
		var req struct {
			Query     string
			Variables map[string]any
		}
		_ = json.Unmarshal(b, &req)
		assert.Equal(t, "fury/test", r.Header.Get("User-Agent"))
		assert.Contains(t, req.Variables["q"], "is:pr is:open", "only open PRs are asked for")
		assert.Contains(t, req.Variables["q"], "assignee:@me", "only PRs assigned to the user are asked for")
		calls++
		if req.Variables["cursor"] == "c1" {
			_, _ = io.WriteString(w, page2)
			return
		}
		_, _ = io.WriteString(w, page1)
	}))
	defer srv.Close()
	c := &github.Client{Endpoint: srv.URL, HTTP: srv.Client(), Token: func(context.Context) (string, error) { return "tok", nil }, UserAgent: "fury/test"}

	prs, err := c.FetchPRs(t.Context())
	require.NoError(t, err)
	require.Len(t, prs, 2, "got %d PRs, calls %d", len(prs), calls)
	require.Equal(t, 2, calls, "got %d PRs", len(prs))
	p := prs[0]
	require.Equal(t, "k/b", p.Repo, "converted: %+v", p)
	require.Equal(t, "failure", p.CIState, "converted: %+v", p)
	require.Equal(t, "review_required", p.ReviewDecision, "converted: %+v", p)
	require.True(t, p.InMergeQueue, "converted: %+v", p)
	require.Equal(t, "mergeable", p.Mergeable, "converted: %+v", p)
	require.Equal(t, "Fixes **it**", p.Body, "converted: %+v", p)
	require.Equal(t, time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), p.CreatedAt.UTC(), "converted: %+v", p)
	require.Equal(t, time.Date(2026, 12, 18, 1, 0, 0, 0, time.UTC), p.UpdatedAt.UTC(), "converted: %+v", p)
	require.Equal(t, "k/c", prs[1].Repo, "second: %+v", prs[1])
	require.True(t, prs[1].IsDraft, "second: %+v", prs[1])
	require.False(t, prs[1].InMergeQueue, "second: %+v", prs[1])
	require.Equal(t, "none", prs[1].CIState, "second: %+v", prs[1])
	assert.Empty(t, prs[1].ReviewDecision, "second: %+v", prs[1])
}

func TestFetchErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"data":null,"errors":[{"message":"Could not resolve"}]}`)
	}))
	defer srv.Close()
	c := &github.Client{Endpoint: srv.URL, HTTP: srv.Client(), Token: func(context.Context) (string, error) { return "tok", nil }}
	_, err := c.FetchPRs(t.Context())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Could not resolve", "got %v", err)
}

func TestNew(t *testing.T) {
	c := github.New("fury/test")
	require.Equal(t, "https://api.github.com/graphql", c.Endpoint, "got %+v", c)
	assert.NotNil(t, c.Token, "got %+v", c)
}

func TestToken(t *testing.T) {
	ctx := t.Context()
	github.ResetToken()
	t.Cleanup(github.ResetToken)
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

func TestGHTokenCachesOnlySuccess(t *testing.T) {
	github.ResetToken()
	t.Cleanup(github.ResetToken)
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	cmd := *github.GHTokenCmd
	t.Cleanup(func() { *github.GHTokenCmd = cmd })

	*github.GHTokenCmd = []string{"false"}
	_, err := github.GHToken(t.Context())
	require.Error(t, err, "not logged in yet")

	*github.GHTokenCmd = []string{"echo", "tok"}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	tok, err := github.GHToken(ctx)
	require.NoError(t, err, "a failure is retried, even with a canceled request")
	require.Equal(t, "tok", tok)

	*github.GHTokenCmd = []string{"false"}
	tok, err = github.GHToken(t.Context())
	require.NoError(t, err, "a token is cached")
	assert.Equal(t, "tok", tok)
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
	}
	down := serve(200, "")
	down.Close()
	cases["network"] = &github.Client{Endpoint: down.URL, HTTP: http.DefaultClient, Token: tok}
	for name, c := range cases {
		_, err := c.FetchPRs(ctx)
		assert.Error(t, err, "%s: expected an error", name)
	}
}

func TestFetchMaxAndCIStates(t *testing.T) {
	node := func(n int, state string) string {
		return `{"number":` + string(rune('0'+n)) + `,"state":"OPEN","mergeable":"MERGEABLE","createdAt":"2026-12-18T01:00:00Z","updatedAt":"2026-12-18T01:00:00Z",
"commits":{"nodes":[{"commit":{"statusCheckRollup":{"state":"` + state + `"}}}]}}`
	}
	body := `{"data":{"search":{"pageInfo":{"hasNextPage":true},"nodes":[` +
		node(1, "SUCCESS") + `,` + node(2, "PENDING") + `,` + node(3, "ERROR") + `]}}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, body) }))
	defer srv.Close()
	c := &github.Client{Endpoint: srv.URL, HTTP: srv.Client(), Token: func(context.Context) (string, error) { return "tok", nil }}
	prs, err := c.FetchPRs(t.Context())
	require.NoError(t, err, "got %+v", prs)
	require.Len(t, prs, github.MaxPRs, "got %d %v", len(prs), err)
	require.Equal(t, "success", prs[0].CIState, "got %+v %v", prs, err)
	require.Equal(t, "pending", prs[1].CIState, "got %+v %v", prs, err)
	assert.Equal(t, "failure", prs[2].CIState, "got %+v %v", prs, err)
}
