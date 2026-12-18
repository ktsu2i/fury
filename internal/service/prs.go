package service

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/github"
)

type PRFetcher interface {
	FetchPRs(context.Context, string, string, github.FetchOptions) ([]github.PR, string, error)
}

type PR struct {
	Repo      string         `json:"repo"`
	Number    int64          `json:"number"`
	Title     string         `json:"title"`
	URL       string         `json:"url"`
	CI        string         `json:"ci"`
	Review    string         `json:"review"`
	Mergeable string         `json:"mergeable"`
	Group     domain.PRGroup `json:"group"`
}

// PRRepos returns the repositories whose PRs are shown: the GitHub
// repositories in fury.yaml, then extra if it names another one. Repositories
// on other hosts are left out.
func (s *Service) PRRepos(extra string) ([]config.Repo, error) {
	repos := slices.Clone(s.Config.Repos)
	if extra != "" {
		r, err := config.ParseRepoRef(extra)
		if err != nil {
			return nil, err
		}
		if !slices.ContainsFunc(repos, func(o config.Repo) bool { return o.Host == r.Host && o.FullName() == r.FullName() }) {
			repos = append(repos, r)
		}
	}
	repos = slices.DeleteFunc(repos, func(r config.Repo) bool { return r.Host != "github.com" })
	if len(repos) == 0 {
		return nil, errors.New("set GitHub repositories in fury.yaml's repos to see their pull requests")
	}
	return repos, nil
}

// PRSource fetches open PRs from GitHub. It keeps each repository's for a
// while, so that pages refetching on every change do not reach GitHub each
// time.
type PRSource struct {
	client PRFetcher
	keep   time.Duration
	mu     sync.Mutex
	kept   map[string]fetched
}

type fetched struct {
	at   time.Time
	rows []PR
}

// NewPRSource returns a source that keeps fetched PRs for keep.
func NewPRSource(client PRFetcher, keep time.Duration) *PRSource {
	return &PRSource{client: client, keep: keep, kept: map[string]fetched{}}
}

// List returns the open PRs of repos in their order, each repository's most
// recently updated first. Repositories not fetched within keep are fetched
// in parallel; if any fetch fails, List fails.
func (p *PRSource) List(ctx context.Context, repos []config.Repo) ([]PR, error) {
	parts := make([][]PR, len(repos))
	errs := make([]error, len(repos))
	var wg sync.WaitGroup
	for i, r := range repos {
		name := r.FullName()
		p.mu.Lock()
		f, ok := p.kept[name]
		p.mu.Unlock()
		if ok && time.Since(f.at) < p.keep {
			parts[i] = f.rows
			continue
		}
		wg.Go(func() {
			at := time.Now()
			parts[i], errs[i] = p.fetch(ctx, r)
			if errs[i] == nil {
				p.mu.Lock()
				p.kept[name] = fetched{at, parts[i]}
				p.mu.Unlock()
			}
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return slices.Concat(parts...), nil
}

// Forget drops every kept result, so that the next List fetches anew.
func (p *PRSource) Forget() {
	p.mu.Lock()
	defer p.mu.Unlock()
	clear(p.kept)
}

func (p *PRSource) fetch(ctx context.Context, r config.Repo) ([]PR, error) {
	prs, _, err := p.client.FetchPRs(ctx, r.Owner, r.Name, github.FetchOptions{})
	if err != nil {
		return nil, err
	}
	rows := make([]PR, 0, len(prs))
	for _, g := range prs {
		group := domain.GroupOf(domain.PRFacts{Queued: g.InMergeQueue, Draft: g.IsDraft, CI: g.CIState, Review: g.ReviewDecision, Mergeable: g.Mergeable})
		rows = append(rows, PR{r.FullName(), g.Number, g.Title, g.URL, g.CIState, g.ReviewDecision, g.Mergeable, group})
	}
	return rows, nil
}
