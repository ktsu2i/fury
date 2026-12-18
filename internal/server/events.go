package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/ktsu2i/fury/internal/service"
)

// broker fans change notifications out to SSE clients (completed with SSE).
type broker struct{}

func newBroker() *broker { return &broker{} }

// changed tells clients that data changed.
func (s *Server) changed() {}

func (s *Server) handleEvents(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}

// syncer runs PR syncs one at a time.
type syncer struct {
	run      sync.Mutex // held while syncing
	mu       sync.Mutex // guards the fields below
	interval time.Duration
	running  bool
	lastErr  string
}

func (s *Server) syncState() (bool, string) {
	s.sync.mu.Lock()
	defer s.sync.mu.Unlock()
	return s.sync.running, s.sync.lastErr
}

// SyncNow syncs one repository (owner/name) or all of them. Concurrent
// calls wait for each other so GitHub is not asked twice at once.
func (s *Server) SyncNow(ctx context.Context, repo string) ([]service.SyncResult, error) {
	if s.gh == nil {
		return nil, errors.New("GitHub client is not configured")
	}
	var repos []service.Repository
	if repo != "" {
		r, err := s.svc.FindRepository(ctx, repo)
		if err != nil {
			return nil, err
		}
		repos = []service.Repository{r}
	} else {
		var err error
		if repos, err = s.svc.ListRepositories(ctx); err != nil {
			return nil, err
		}
	}
	s.sync.mu.Lock()
	s.sync.running = true
	s.sync.mu.Unlock()
	s.changed()

	s.sync.run.Lock()
	results := []service.SyncResult{}
	var errs []error
	for _, r := range repos {
		res, err := s.svc.SyncPRs(ctx, s.gh, r.ID, false)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", r.FullName, err))
			continue
		}
		results = append(results, res)
	}
	s.sync.run.Unlock()

	err := errors.Join(errs...)
	s.sync.mu.Lock()
	s.sync.running = false
	s.sync.lastErr = ""
	if err != nil {
		s.sync.lastErr = err.Error()
	}
	s.sync.mu.Unlock()
	s.changed()
	return results, err
}
