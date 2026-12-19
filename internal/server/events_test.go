package server_test

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/server"
	"github.com/ktsu2i/fury/internal/service"
)

func TestSSEOnExternalWrite(t *testing.T) {
	dir := t.TempDir()
	s := server.New(&service.Service{Dir: dir}, server.Options{})
	orig := *server.Heartbeat
	*server.Heartbeat = 10 * time.Millisecond
	defer func() { *server.Heartbeat = orig }()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan struct{})
	go func() { defer close(done); s.Run(ctx) }()
	defer func() { cancel(); <-done }()

	srv := httptest.NewServer(s)
	defer srv.Close()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/events", nil)
	req.Host = strings.Replace(srv.Listener.Addr().String(), "127.0.0.1", "localhost", 1)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	ct := res.Header.Get("Content-Type")
	require.Equal(t, "text/event-stream", ct, "content type")
	lines := make(chan string, 16)
	go func() {
		sc := bufio.NewScanner(res.Body)
		for sc.Scan() {
			lines <- sc.Text()
		}
	}()
	waitFor := func(want string) {
		t.Helper()
		deadline := time.After(3 * time.Second)
		for {
			select {
			case l := <-lines:
				if l == want {
					return
				}
			case <-deadline:
				require.Failf(t, "timed out", "no %q", want)
			}
		}
	}
	waitFor("event: hello")
	waitFor(": ping")
	require.NoError(t, os.Mkdir(filepath.Join(dir, "tasks"), 0755))
	waitFor("event: change")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tasks", "test.tmp"), nil, 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "fury.yaml"), nil, 0600))
	waitFor("event: change")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tasks", "TASK-1.md"), []byte("changed"), 0600))
	waitFor("event: change")
}

func TestCloseStreams(t *testing.T) {
	s := server.New(&service.Service{Dir: t.TempDir()}, server.Options{})
	srv := httptest.NewServer(s)
	defer srv.Close()

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/api/events", nil)
	req.Host = strings.Replace(srv.Listener.Addr().String(), "127.0.0.1", "localhost", 1)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	ended := make(chan error, 1)
	go func() { _, err := io.Copy(io.Discard, res.Body); ended <- err }()

	s.CloseStreams()
	s.CloseStreams() // a second call is harmless
	select {
	case err := <-ended:
		require.NoError(t, err)
	case <-time.After(3 * time.Second):
		require.Fail(t, "the stream stayed open")
	}
}

type noFlush struct{ http.ResponseWriter }

func TestWatcherErrors(t *testing.T) {
	s := server.New(&service.Service{Dir: t.TempDir()}, server.Options{})
	s.TestBurst()
	w := httptest.NewRecorder()
	s.ServeHTTP(noFlush{w}, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://localhost:4747/api/events", http.NoBody))
	require.Equal(t, http.StatusInternalServerError, w.Code)
	fail := errors.New("unavailable")
	original := *server.NewWatcher
	defer func() { *server.NewWatcher = original }()
	*server.NewWatcher = func() (*fsnotify.Watcher, error) { return new(fsnotify.Watcher), fail }
	s.Run(t.Context())
	add := func(string) error { return fail }
	errs := make(chan error, 1)
	errs <- fail
	close(errs)
	server.Watch(s, t.Context(), nil, errs, add)
	events := make(chan fsnotify.Event)
	close(events)
	server.Watch(s, t.Context(), events, nil, add)
}
