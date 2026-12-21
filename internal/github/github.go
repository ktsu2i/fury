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

type PR struct {
	Repo           string // owner/name
	Number         int64
	Title          string
	Body           string
	URL            string
	IsDraft        bool
	InMergeQueue   bool
	CIState        string // pending / success / failure / none
	ReviewDecision string // approved / changes_requested / review_required / ""
	Mergeable      string // mergeable / conflicting / unknown
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Client struct {
	Endpoint  string
	HTTP      *http.Client
	Token     func(ctx context.Context) (string, error)
	UserAgent string
}

func New(userAgent string) *Client {
	return &Client{
		UserAgent: userAgent,
		Endpoint:  "https://api.github.com/graphql",
		HTTP:      &http.Client{Timeout: 30 * time.Second},
		Token:     GHToken,
	}
}

var (
	tokenMu sync.Mutex
	token   string
)

// Only a token is cached: a failure such as running before `gh auth login`
// must not stick until the server restarts. The lookup is detached from the
// request so that a closed tab does not fail it for the requests waiting on it.
func GHToken(ctx context.Context) (string, error) {
	tokenMu.Lock()
	defer tokenMu.Unlock()
	if token != "" {
		return token, nil
	}
	tok, err := lookupToken(context.WithoutCancel(ctx))
	if err != nil {
		return "", err
	}
	token = tok
	return token, nil
}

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

const assignedQuery = "is:pr is:open archived:false assignee:@me sort:updated-desc"

const prQuery = `query($q: String!, $cursor: String) {
  search(query: $q, type: ISSUE, first: 50, after: $cursor) {
    pageInfo { hasNextPage endCursor }
    nodes {
      ... on PullRequest {
        number title body url createdAt updatedAt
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
	Body           string
	URL            string
	Repository     struct{ NameWithOwner string }
	IsDraft        bool
	IsInMergeQueue bool
	ReviewDecision *string
	Mergeable      string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Commits        struct {
		Nodes []struct {
			Commit struct {
				StatusCheckRollup *struct{ State string }
			}
		}
	}
}

const maxPRs = 200

// FetchPRs runs one search across every repository, however many the caller
// shows, so callers pick their repositories from the result.
func (c *Client) FetchPRs(ctx context.Context) ([]PR, error) {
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
			if len(out) >= maxPRs {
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
		Repo: n.Repository.NameWithOwner, Number: n.Number, Title: n.Title, Body: n.Body, URL: n.URL,
		IsDraft: n.IsDraft, InMergeQueue: n.IsInMergeQueue, Mergeable: strings.ToLower(n.Mergeable), CIState: "none",
		CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt,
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
	req.Header.Set("User-Agent", c.UserAgent)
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
