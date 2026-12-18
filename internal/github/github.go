// Package github fetches pull requests from the GitHub GraphQL API.
// Authentication is left to the gh CLI: the token comes from `gh auth token`
// (or GH_TOKEN / GITHUB_TOKEN), read once per process.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// PR is a pull request as fury stores it.
type PR struct {
	Number          int64
	Title           string
	URL             string
	Body            string
	Author          string
	HeadRef         string
	HeadSHA         string
	State           string // open / closed / merged
	IsDraft         bool
	CIState         string // pending / success / failure / none
	ReviewDecision  string // approved / changes_requested / review_required / ""
	ReviewRequested bool   // the viewer is asked to review
	Mergeable       string // mergeable / conflicting / unknown
	Additions       int64
	Deletions       int64
	CommitMessages  []string // recent commits, for Task-ID trailers
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Client talks to the GraphQL endpoint.
type Client struct {
	Endpoint string
	HTTP     *http.Client
	Token    func(ctx context.Context) (string, error)
}

// New returns a client for github.com using gh's token.
func New() *Client {
	return &Client{
		Endpoint: "https://api.github.com/graphql",
		HTTP:     &http.Client{Timeout: 30 * time.Second},
		Token:    GHToken,
	}
}

var (
	tokenOnce sync.Once
	token     string
	errToken  error
)

// GHToken returns GH_TOKEN, GITHUB_TOKEN, or the output of `gh auth token`.
func GHToken(ctx context.Context) (string, error) {
	tokenOnce.Do(func() { token, errToken = lookupToken(ctx) })
	return token, errToken
}

// ghTokenCmd prints the gh CLI's token (tests replace it).
var ghTokenCmd = []string{"gh", "auth", "token"}

func lookupToken(ctx context.Context) (string, error) {
	for _, k := range []string{"GH_TOKEN", "GITHUB_TOKEN"} {
		if v := os.Getenv(k); v != "" {
			return v, nil
		}
	}
	out, err := exec.CommandContext(ctx, ghTokenCmd[0], ghTokenCmd[1:]...).Output()
	if err != nil {
		return "", fmt.Errorf("get a GitHub token with `gh auth token` (run `gh auth login` first): %w", err)
	}
	tok := strings.TrimSpace(string(out))
	if tok == "" {
		return "", errors.New("`gh auth token` returned no token; run `gh auth login`")
	}
	return tok, nil
}

const prQuery = `query($owner: String!, $name: String!, $cursor: String) {
  viewer { login }
  repository(owner: $owner, name: $name) {
    pullRequests(first: 50, after: $cursor, orderBy: {field: UPDATED_AT, direction: DESC}) {
      pageInfo { hasNextPage endCursor }
      nodes {
        number title url body
        author { login }
        headRefName headRefOid state isDraft reviewDecision mergeable
        additions deletions createdAt updatedAt
        reviewRequests(first: 20) { nodes { requestedReviewer { ... on User { login } } } }
        commits(last: 20) { nodes { commit { message statusCheckRollup { state } } } }
      }
    }
  }
}`

type gqlResponse struct {
	Data struct {
		Viewer     struct{ Login string }
		Repository *struct {
			PullRequests struct {
				PageInfo struct {
					HasNextPage bool
					EndCursor   string
				}
				Nodes []gqlPR
			}
		}
	}
	Errors []struct{ Message string }
}

type gqlPR struct {
	Number         int64
	Title          string
	URL            string
	Body           string
	Author         *struct{ Login string }
	HeadRefName    string
	HeadRefOid     string
	State          string
	IsDraft        bool
	ReviewDecision *string
	Mergeable      string
	Additions      int64
	Deletions      int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ReviewRequests struct {
		Nodes []struct {
			RequestedReviewer *struct{ Login string }
		}
	}
	Commits struct {
		Nodes []struct {
			Commit struct {
				Message           string
				StatusCheckRollup *struct{ State string }
			}
		}
	}
}

// FetchOptions bounds a fetch.
type FetchOptions struct {
	// Since stops paging at PRs not updated since then. Zero fetches up to Max.
	Since time.Time
	// Max caps the number of PRs (default 200).
	Max int
}

// FetchPRs returns PRs of owner/name, most recently updated first, and the
// login of the authenticated user.
func (c *Client) FetchPRs(ctx context.Context, owner, name string, opts FetchOptions) ([]PR, string, error) {
	if opts.Max <= 0 {
		opts.Max = 200
	}
	var out []PR
	var viewer string
	cursor := ""
	for {
		vars := map[string]any{"owner": owner, "name": name, "cursor": nil}
		if cursor != "" {
			vars["cursor"] = cursor
		}
		var resp gqlResponse
		if err := c.do(ctx, prQuery, vars, &resp); err != nil {
			return nil, "", err
		}
		if resp.Data.Repository == nil {
			return nil, "", fmt.Errorf("repository %s/%s not found on GitHub", owner, name)
		}
		viewer = resp.Data.Viewer.Login
		page := resp.Data.Repository.PullRequests
		for _, n := range page.Nodes {
			if !opts.Since.IsZero() && n.UpdatedAt.Before(opts.Since) {
				return out, viewer, nil
			}
			out = append(out, convert(n, viewer))
			if len(out) >= opts.Max {
				return out, viewer, nil
			}
		}
		if !page.PageInfo.HasNextPage {
			return out, viewer, nil
		}
		cursor = page.PageInfo.EndCursor
	}
}

func convert(n gqlPR, viewer string) PR {
	p := PR{
		Number: n.Number, Title: n.Title, URL: n.URL, Body: n.Body, HeadRef: n.HeadRefName, HeadSHA: n.HeadRefOid,
		State: strings.ToLower(n.State), IsDraft: n.IsDraft, Mergeable: strings.ToLower(n.Mergeable),
		Additions: n.Additions, Deletions: n.Deletions, CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt, CIState: "none",
	}
	if n.Author != nil {
		p.Author = n.Author.Login
	}
	if n.ReviewDecision != nil {
		p.ReviewDecision = strings.ToLower(*n.ReviewDecision)
	}
	for _, r := range n.ReviewRequests.Nodes {
		if r.RequestedReviewer != nil && viewer != "" && strings.EqualFold(r.RequestedReviewer.Login, viewer) {
			p.ReviewRequested = true
		}
	}
	for _, c := range n.Commits.Nodes {
		p.CommitMessages = append(p.CommitMessages, c.Commit.Message)
	}
	if k := len(n.Commits.Nodes); k > 0 {
		if roll := n.Commits.Nodes[k-1].Commit.StatusCheckRollup; roll != nil {
			switch roll.State {
			case "SUCCESS":
				p.CIState = "success"
			case "FAILURE", "ERROR":
				p.CIState = "failure"
			case "PENDING", "EXPECTED":
				p.CIState = "pending"
			}
		}
	}
	return p
}

func (c *Client) do(ctx context.Context, query string, vars map[string]any, out *gqlResponse) error {
	tok, err := c.Token(ctx)
	if err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]any{"query": query, "variables": vars})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "fury")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("GitHub API: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub API: %s", res.Status)
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return fmt.Errorf("GitHub API: decode: %w", err)
	}
	if len(out.Errors) > 0 {
		msgs := make([]string, len(out.Errors))
		for i, e := range out.Errors {
			msgs[i] = e.Message
		}
		return fmt.Errorf("GitHub API: %s", strings.Join(msgs, "; "))
	}
	return nil
}
