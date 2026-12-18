package service

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gofrs/flock"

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

func cache() (string, []byte, []PR, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", nil, nil, err
	}
	path := filepath.Join(home, ".fury", "cache", "prs.json")
	b, err := os.ReadFile(path)
	rows := []PR{}
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	} else if err == nil {
		err = json.Unmarshal(b, &rows)
	}
	return path, b, rows, err
}

func PRs(repo, group string, limit int) ([]PR, error) {
	_, _, rows, err := cache()
	if err != nil {
		return nil, err
	}
	group = strings.ReplaceAll(group, "-", "_")
	rows = slices.DeleteFunc(rows, func(p PR) bool { return repo != "" && p.Repo != repo || group != "" && group != string(p.Group) })
	if limit > 0 && len(rows) > limit {
		rows = rows[:limit]
	}
	return rows, nil
}

func (s *Service) Sync(ctx context.Context, client PRFetcher, repo string) ([]PR, error) {
	repos := s.Config.Repos
	if repo != "" {
		r, err := config.ParseRepoRef(repo)
		if err != nil {
			return nil, err
		}
		repos = []config.Repo{r}
	}
	if len(repos) == 0 {
		return nil, errors.New("set repos in fury.yaml or specify --repo")
	}
	updated := []PR{}
	for _, r := range repos {
		if r.Host != "github.com" {
			return nil, errors.New("PR sync requires a GitHub repository")
		}
		prs, _, err := client.FetchPRs(ctx, r.Owner, r.Name, github.FetchOptions{})
		if err != nil {
			return nil, err
		}
		for _, p := range prs {
			group := domain.GroupOf(domain.PRFacts{State: p.State, Draft: p.IsDraft, CI: p.CIState, Review: p.ReviewDecision, ReviewRequested: p.ReviewRequested, Mergeable: p.Mergeable})
			updated = append(updated, PR{r.FullName(), p.Number, p.Title, p.URL, p.CIState, p.ReviewDecision, p.Mergeable, group})
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(home, ".fury", "cache")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	lock := flock.New(filepath.Join(dir, "prs.lock"))
	if err = lock.Lock(); err != nil {
		return nil, err
	}
	defer func() { _ = lock.Unlock() }()
	path, old, rows, err := cache()
	if err != nil {
		return nil, err
	}
	rows = slices.DeleteFunc(rows, func(p PR) bool {
		return slices.ContainsFunc(repos, func(r config.Repo) bool { return r.FullName() == p.Repo })
	})
	data, _ := json.Marshal(append(updated, rows...)) // PR contains only strings and a number
	return updated, save(path, old, data)
}
