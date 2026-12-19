// Package github fetches the open pull requests assigned to the
// authenticated user from the GitHub GraphQL API.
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

// PR is a pull request as GitHub reports it.
type PR struct {
	Repo           string // owner/name
	Number         int64
	Title          string
	URL            string
	IsDraft        bool
	InMergeQueue   bool
	CIState        string // pending / success / failure / none
	ReviewDecision string // approved / changes_requested / review_required / ""
	Mergeable      string // mergeable / conflicting / unknown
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

// assignedQuery is the search that FetchPRs runs: the open pull requests
// assigned to the authenticated user, in repositories that are not archived.
const assignedQuery = "is:pr is:open archived:false assignee:@me sort:updated-desc"

const prQuery = `query($q: String!, $cursor: String) {
  search(query: $q, type: ISSUE, first: 50, after: $cursor) {
    pageInfo { hasNextPage endCursor }
    nodes {
      ... on PullRequest {
        number title url
        repository { nameWithOwner }
        isDraft isInMergeQueue reviewDecision mergeable
        commits(last: 1) { nodes { commit { statusCheckRollup { state } } } }
      }
    }
  }
}`

type gqlResponse struct {
	Data struct {
		Search struct {
			PageInfo struct {
				HasNextPage bool
				EndCursor   string
			}
			Nodes []gqlPR
		}
	}
	Errors []struct{ Message string }
}

type gqlPR struct {
	Number         int64
	Title          string
	URL            string
	Repository     struct{ NameWithOwner string }
	IsDraft        bool
	IsInMergeQueue bool
	ReviewDecision *string
	Mergeable      string
	Commits        struct {
		Nodes []struct {
			Commit struct {
				StatusCheckRollup *struct{ State string }
			}
		}
	}
}

// FetchOptions bounds a fetch.
type FetchOptions struct {
	// Max caps the number of PRs (default 200).
	Max int
}

// FetchPRs returns the open pull requests assigned to the authenticated
// user, across every repository, most recently updated first. It is one
// search however many repositories the caller shows, so callers pick their
// repositories from the result.
func (c *Client) FetchPRs(ctx context.Context, opts FetchOptions) ([]PR, error) {
	if opts.Max <= 0 {
		opts.Max = 200
	}
	var out []PR
	cursor := ""
	for {
		vars := map[string]any{"q": assignedQuery, "cursor": nil}
		if cursor != "" {
			vars["cursor"] = cursor
		}
		var resp gqlResponse
		if err := c.do(ctx, prQuery, vars, &resp); err != nil {
			return nil, err
		}
		page := resp.Data.Search
		for _, n := range page.Nodes {
			out = append(out, convert(n))
			if len(out) >= opts.Max {
				return out, nil
			}
		}
		if !page.PageInfo.HasNextPage {
			return out, nil
		}
		cursor = page.PageInfo.EndCursor
	}
}

func convert(n gqlPR) PR {
	p := PR{
		Repo: n.Repository.NameWithOwner, Number: n.Number, Title: n.Title, URL: n.URL,
		IsDraft: n.IsDraft, InMergeQueue: n.IsInMergeQueue, Mergeable: strings.ToLower(n.Mergeable), CIState: "none",
	}
	if n.ReviewDecision != nil {
		p.ReviewDecision = strings.ToLower(*n.ReviewDecision)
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
