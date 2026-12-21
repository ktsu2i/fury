package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/github"
)

type PRFetcher interface {
	FetchPRs(context.Context) ([]github.PR, error)
}

type PR struct {
	Repo      string         `json:"repo"`
	Number    int64          `json:"number"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	URL       string         `json:"url"`
	CI        string         `json:"ci"`
	Review    string         `json:"review"`
	Mergeable string         `json:"mergeable"`
	Group     domain.PRGroup `json:"group"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func (s *Service) PRRepos(extra string) ([]config.Repo, error) {
	cfg, err := s.Config()
	if err != nil {
		return nil, err
	}
	repos := slices.Clone(cfg.Repos)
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

// PRSource keeps the result for a while, so that pages refetching on every
// change do not reach GitHub each time.
type PRSource struct {
	client PRFetcher
	keep   time.Duration
	mu     sync.Mutex
	at     time.Time
	kept   []github.PR // nil until a fetch succeeds
}

func NewPRSource(client PRFetcher, keep time.Duration) *PRSource {
	return &PRSource{client: client, keep: keep}
}

func (p *PRSource) List(ctx context.Context, repos []config.Repo) ([]PR, error) {
	prs, err := p.assigned(ctx)
	if err != nil {
		return nil, err
	}
	var rows []PR
	for _, r := range repos {
		name := r.FullName()
		for _, g := range prs {
			if !strings.EqualFold(g.Repo, name) {
				continue
			}
			group := domain.GroupOf(domain.PRFacts{Queued: g.InMergeQueue, Draft: g.IsDraft, CI: g.CIState, Review: g.ReviewDecision, Mergeable: g.Mergeable})
			rows = append(rows, PR{name, g.Number, g.Title, g.Body, g.URL, g.CIState, g.ReviewDecision, g.Mergeable, group, g.CreatedAt, g.UpdatedAt})
		}
	}
	return rows, nil
}

func (p *PRSource) assigned(ctx context.Context) ([]github.PR, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.kept != nil && time.Since(p.at) < p.keep {
		return p.kept, nil
	}
	at := time.Now()
	prs, err := p.client.FetchPRs(ctx)
	if err != nil {
		return nil, err
	}
	if prs == nil {
		prs = []github.PR{}
	}
	p.at, p.kept = at, prs
	return prs, nil
}

func (p *PRSource) Forget() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.kept = nil
}
