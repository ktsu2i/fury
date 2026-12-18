package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/service"
)

// broker fans change notifications out to SSE clients. A notification
// carries no payload: clients refetch what they show.
type broker struct {
	mu   sync.Mutex
	subs map[chan struct{}]struct{}
}

func newBroker() *broker { return &broker{subs: map[chan struct{}]struct{}{}} }

func (b *broker) subscribe() chan struct{} {
	ch := make(chan struct{}, 1)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

func (b *broker) unsubscribe(ch chan struct{}) {
	b.mu.Lock()
	delete(b.subs, ch)
	b.mu.Unlock()
}

func (b *broker) publish() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case ch <- struct{}{}:
		default: // a notification is already pending
		}
	}
}

// changed tells clients that data changed.
func (s *Server) changed() { s.events.publish() }

// heartbeat keeps proxies and the browser from closing an idle stream.
var heartbeat = 25 * time.Second

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, errors.New("streaming unsupported"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	ch := s.events.subscribe()
	defer s.events.unsubscribe(ch)
	fmt.Fprint(w, "retry: 2000\nevent: hello\ndata: {}\n\n")
	fl.Flush()
	t := time.NewTicker(heartbeat)
	defer t.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			fmt.Fprint(w, "event: change\ndata: {}\n\n")
			fl.Flush()
		case <-t.C:
			fmt.Fprint(w, ": ping\n\n")
			fl.Flush()
		}
	}
}

// watchInterval is how often PRAGMA data_version is polled.
var watchInterval = 400 * time.Millisecond

// watch notices writes by other processes (the CLI, Agents): data_version
// changes on this connection whenever another connection commits.
func (s *Server) watch(ctx context.Context) {
	conn, err := s.svc.DB().Conn(ctx)
	if err != nil {
		s.log.Error("watch", "err", err)
		return
	}
	defer func() { _ = conn.Close() }()
	var last int64 = -1
	t := time.NewTicker(watchInterval)
	defer t.Stop()
	for {
		var v int64
		err := conn.QueryRowContext(ctx, "PRAGMA data_version").Scan(&v)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			s.log.Warn("watch", "err", err)
		default:
			if last != -1 && v != last {
				s.changed()
			}
			last = v
		}
		select {
		case <-ctx.Done():
		case <-t.C:
		}
	}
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

// syncTick is how often the loop checks whether a repository is due.
var syncTick = 20 * time.Second

// syncLoop syncs each repository when the interval (fury.yaml
// pr_sync.interval, default 3m) has passed since its last sync.
func (s *Server) syncLoop(ctx context.Context) {
	if s.gh == nil {
		return
	}
	t := time.NewTicker(syncTick)
	defer t.Stop()
	for ctx.Err() == nil {
		s.syncDue(ctx)
		select {
		case <-ctx.Done():
		case <-t.C:
		}
	}
}

func (s *Server) syncDue(ctx context.Context) {
	interval := s.sync.interval
	if cfg, err := s.svc.Config(ctx); err == nil {
		// Repositories added to fury.yaml get registered and synced.
		if err := s.svc.ApplyConfig(ctx, cfg); err != nil && ctx.Err() == nil {
			s.log.Warn("apply fury.yaml", "err", err)
		}
		if interval == 0 {
			interval = cfg.PRSync.Interval
		}
	} else if interval == 0 {
		interval = config.DefaultPRSyncInterval
	}
	repos, err := s.svc.ListRepositories(ctx)
	if err != nil {
		return
	}
	now := time.Now()
	for _, r := range repos {
		last := domain.ParseTime(r.PRSyncedAt)
		if !last.IsZero() && now.Sub(last) < interval {
			continue
		}
		if _, err := s.SyncNow(ctx, r.FullName); err != nil && ctx.Err() == nil {
			s.log.Warn("pr sync", "repo", r.FullName, "err", err)
		}
	}
}

// Run starts background work (change notifications and PR sync) and returns
// once ctx has ended and that work has stopped.
func (s *Server) Run(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Go(func() { s.watch(ctx) })
	wg.Go(func() { s.syncLoop(ctx) })
	wg.Wait()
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
	s.sync.run.Lock()
	defer s.sync.run.Unlock()
	s.setSyncing(true, "")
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
	err := errors.Join(errs...)
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	s.setSyncing(false, msg)
	return results, err
}

func (s *Server) setSyncing(running bool, lastErr string) {
	s.sync.mu.Lock()
	s.sync.running = running
	if !running {
		s.sync.lastErr = lastErr
	}
	s.sync.mu.Unlock()
	s.changed()
}
