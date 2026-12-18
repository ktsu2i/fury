package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/ktsu2i/fury/internal/service"

	"github.com/fsnotify/fsnotify"
)

// broker fans change notifications out to SSE clients. A notification
// carries no payload: clients refetch what they show.
type broker struct {
	mu     sync.Mutex
	subs   map[chan struct{}]struct{}
	closed chan struct{} // closed when streams must end
	once   sync.Once
}

func newBroker() *broker {
	return &broker{subs: map[chan struct{}]struct{}{}, closed: make(chan struct{})}
}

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

// CloseStreams ends every open event stream, now and later. http.Server.Shutdown
// waits for handlers to return but does not cancel their requests, so an open
// stream would hold shutdown until its timeout: register this with
// RegisterOnShutdown.
func (s *Server) CloseStreams() { s.events.once.Do(func() { close(s.events.closed) }) }

// changed tells clients that data changed.
func (s *Server) changed() { s.events.publish() }

// heartbeat keeps proxies and the browser from closing an idle stream.
var newWatcher = fsnotify.NewWatcher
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
		case <-s.events.closed:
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

// Run watches the root too because a checkout can replace a whole folder.
func (s *Server) Run(ctx context.Context) {
	watcher, err := newWatcher()
	if err != nil {
		s.log.Error("watch tasks", "error", err)
		return
	}
	defer func() { _ = watcher.Close() }()
	s.watch(ctx, watcher.Events, watcher.Errors, watcher.Add)
}

func (s *Server) watch(ctx context.Context, events <-chan fsnotify.Event, failures <-chan error, add func(string) error) {
	watch := func() {
		for _, name := range append([]string{""}, service.Folders...) {
			path := filepath.Join(s.svc.Dir, name)
			if err := add(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				s.log.Warn("watch", "error", err)
			}
		}
	}
	watch()
	var pending <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case err, ok := <-failures:
			if !ok {
				return
			}
			s.log.Warn("watch", "error", err)
			s.changed()
		case event, ok := <-events:
			if !ok {
				return
			}
			if slices.Contains(service.Folders, filepath.Base(event.Name)) {
				watch()
			} else if filepath.Ext(event.Name) != ".md" {
				continue
			}
			if pending == nil {
				pending = time.After(80 * time.Millisecond)
			}
		case <-pending:
			pending = nil
			s.changed()
		}
	}
}
