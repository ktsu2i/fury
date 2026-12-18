package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

// Repository is a managed repository.
type Repository struct {
	ID         int64  `json:"id"`
	RemoteURL  string `json:"remote_url"`
	Owner      string `json:"owner"`
	Name       string `json:"name"`
	FullName   string `json:"full_name"`
	Path       string `json:"path,omitempty"`
	PRSyncedAt string `json:"pr_synced_at,omitempty"`
}

func toRepository(r sqlc.Repository) Repository {
	return Repository{
		ID: r.ID, RemoteURL: r.RemoteUrl, Owner: r.Owner, Name: r.Name,
		FullName: r.Owner + "/" + r.Name, Path: r.Path, PRSyncedAt: r.PrSyncedAt.String,
	}
}

// EnsureRepository registers the repository (or refreshes its path) and
// copies the priority order from its config.
func (s *Service) EnsureRepository(ctx context.Context, repo config.Repo, cfg *config.Config) (Repository, error) {
	var out Repository
	err := s.tx(ctx, func(q *sqlc.Queries) error {
		r, err := q.UpsertRepository(ctx, sqlc.UpsertRepositoryParams{
			RemoteUrl: repo.RemoteURL, Owner: repo.Owner, Name: repo.Name, Path: repo.Root, CreatedAt: s.now(),
		})
		if err != nil {
			return fmt.Errorf("register repository: %w", err)
		}
		if err := q.DeletePriorities(ctx, r.ID); err != nil {
			return err
		}
		for i, p := range cfg.Priorities.Values {
			if err := q.InsertPriority(ctx, sqlc.InsertPriorityParams{RepositoryID: r.ID, Value: p, Position: int64(i)}); err != nil {
				return err
			}
		}
		out = toRepository(r)
		return nil
	})
	return out, err
}

// FindRepository looks a repository up by owner/name or by name alone.
func (s *Service) FindRepository(ctx context.Context, ref string) (Repository, error) {
	if owner, name, ok := strings.Cut(ref, "/"); ok {
		r, err := s.q.GetRepositoryByName(ctx, sqlc.GetRepositoryByNameParams{Owner: owner, Name: name})
		if err != nil {
			return Repository{}, notFound(err, "repository %s", ref)
		}
		return toRepository(r), nil
	}
	all, err := s.q.ListRepositories(ctx)
	if err != nil {
		return Repository{}, err
	}
	var hits []sqlc.Repository
	for _, r := range all {
		if r.Name == ref {
			hits = append(hits, r)
		}
	}
	switch len(hits) {
	case 0:
		return Repository{}, fmt.Errorf("repository %s: %w", ref, ErrNotFound)
	case 1:
		return toRepository(hits[0]), nil
	default:
		return Repository{}, fmt.Errorf("repository name %q is ambiguous; use owner/name", ref)
	}
}

// GetRepository returns a repository by id.
func (s *Service) GetRepository(ctx context.Context, id int64) (Repository, error) {
	r, err := s.q.GetRepository(ctx, id)
	if err != nil {
		return Repository{}, notFound(err, "repository %d", id)
	}
	return toRepository(r), nil
}

// ListRepositories returns all managed repositories.
func (s *Service) ListRepositories(ctx context.Context) ([]Repository, error) {
	rs, err := s.q.ListRepositories(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Repository, len(rs))
	for i, r := range rs {
		out[i] = toRepository(r)
	}
	return out, nil
}
