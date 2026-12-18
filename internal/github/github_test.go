package github

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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
		if r.Header.Get("Authorization") != "bearer tok" {
			t.Errorf("auth header %q", r.Header.Get("Authorization"))
		}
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
	c := &Client{Endpoint: srv.URL, HTTP: srv.Client(), Token: func(context.Context) (string, error) { return "tok", nil }}

	prs, viewer, err := c.FetchPRs(context.Background(), "k", "b", FetchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if viewer != "ktsu2i" || len(prs) != 2 || calls != 2 {
		t.Fatalf("got %d PRs, viewer %q, calls %d", len(prs), viewer, calls)
	}
	p := prs[0]
	if p.State != "open" || p.CIState != "failure" || p.ReviewDecision != "review_required" || !p.ReviewRequested ||
		p.Mergeable != "mergeable" || p.Author != "claude" || p.CommitMessages[0] != "fix" {
		t.Errorf("converted: %+v", p)
	}
	if prs[1].State != "merged" || prs[1].CIState != "none" || prs[1].ReviewDecision != "" {
		t.Errorf("second: %+v", prs[1])
	}

	calls = 0
	prs, _, err = c.FetchPRs(context.Background(), "k", "b", FetchOptions{Since: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)})
	if err != nil || len(prs) != 1 || calls != 2 {
		t.Errorf("since: %d PRs, %d calls, %v", len(prs), calls, err)
	}
}

func TestFetchErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"data":{"viewer":{"login":"x"},"repository":null},"errors":[{"message":"Could not resolve"}]}`)
	}))
	defer srv.Close()
	c := &Client{Endpoint: srv.URL, HTTP: srv.Client(), Token: func(context.Context) (string, error) { return "tok", nil }}
	_, _, err := c.FetchPRs(context.Background(), "k", "b", FetchOptions{})
	if err == nil || !strings.Contains(err.Error(), "Could not resolve") {
		t.Errorf("got %v", err)
	}
}
