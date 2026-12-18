package server_test

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/dbtest"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/server"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/store"
)

func TestSSEOnExternalWrite(t *testing.T) {
	s, svc := server.NewTestServer(t, nil)
	server.Seed(t, svc)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go s.Watch(ctx)

	srv := httptest.NewServer(s)
	defer srv.Close()
	s.SetPort(0) // the test server picks its own port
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
	time.Sleep(2 * server.WatchInterval())

	// A write through a separate connection, as the CLI would make.
	other, err := store.Open(ctx, dbPath(t, svc))
	require.NoError(t, err)
	defer other.Close()
	_, err = other.Exec(`UPDATE tasks SET title = 'changed' WHERE id = 1`)
	require.NoError(t, err)
	waitFor("event: change")
}

func dbPath(t *testing.T, svc *service.Service) string {
	t.Helper()
	var seq int
	var name, file string
	require.NoError(t, svc.DB().QueryRow("PRAGMA database_list").Scan(&seq, &name, &file))
	return file
}

func TestSyncDue(t *testing.T) {
	s, svc := server.NewTestServer(t, nil)
	server.Seed(t, svc)
	gh := &countingGH{}
	s.SetGitHub(gh)
	s.SyncDue(t.Context())
	s.SyncDue(t.Context())
	assert.Equal(t, 1, gh.n, "second check within the interval should not sync")
	s.SetSyncInterval(time.Nanosecond)
	s.SyncDue(t.Context())
	assert.Equal(t, 2, gh.n, "due repository should sync")
}

type countingGH struct{ n int }

func (c *countingGH) FetchPRs(context.Context, string, string, github.FetchOptions) ([]github.PR, string, error) {
	c.n++
	return nil, "me", nil
}

// syncLog is a goroutine-safe log buffer.
type syncLog struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *syncLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *syncLog) has(s string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Contains(l.b.String(), s)
}

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	require.Eventually(t, cond, 3*time.Second, 5*time.Millisecond, "timed out waiting for %s", what)
}

func TestWatchErrors(t *testing.T) {
	db, inj := dbtest.Open(t)
	var log syncLog
	s := server.New(service.New(db), server.Options{Logger: slog.New(slog.NewTextHandler(&log, nil))})

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	s.Watch(ctx) // no connection with a canceled context
	assert.True(t, log.has("level=ERROR msg=watch"), "log: %s", log.b.String())

	ctx, cancel = context.WithCancel(t.Context())
	done := make(chan struct{})
	inj.Arm(2) // Conn takes no statement; the first poll fails
	go func() { s.Watch(ctx); close(done) }()
	waitUntil(t, "a failed poll", func() bool { return log.has("level=WARN msg=watch") })
	cancel()
	<-done
}

type errGH struct{ calls chan struct{} }

func (g *errGH) FetchPRs(context.Context, string, string, github.FetchOptions) ([]github.PR, string, error) {
	select {
	case g.calls <- struct{}{}:
	default:
	}
	return nil, "", errors.New("offline")
}

func TestSyncLoopAndRun(t *testing.T) {
	// Run's watcher holds a connection of its own, so this needs a real
	// database rather than dbtest's single connection.
	s, svc := server.NewTestServer(t, nil)
	server.Seed(t, svc)
	var log syncLog
	s.SetLogger(slog.New(slog.NewTextHandler(&log, nil)))
	gh := &errGH{calls: make(chan struct{}, 1)}
	s.SetGitHub(gh)
	s.SetSyncInterval(time.Nanosecond)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()
	<-gh.calls
	<-gh.calls // a second tick
	waitUntil(t, "a sync warning", func() bool { return log.has("msg=\"pr sync\"") })
	cancel()
	<-done

	// No GitHub client: the loop does not start.
	s.SetGitHub(nil)
	s.SyncLoop(t.Context())

	// fury.yaml's interval applies when the server sets none.
	s.SetGitHub(gh)
	s.SetSyncInterval(0)
	s.SyncDue(t.Context())

	select { // drop the call of the round above
	case <-gh.calls:
	default:
	}

	// A failing repository list skips the round. The statements before it
	// load fury.yaml (1) and apply it (2, 3).
	fs, fsvc, inj := server.FaultServer(t)
	var fsLog syncLog
	fs.SetLogger(slog.New(slog.NewTextHandler(&fsLog, nil)))
	fs.SetGitHub(gh)
	fs.SetSyncInterval(time.Nanosecond)
	inj.Arm(4)
	fs.SyncDue(t.Context())
	select {
	case <-gh.calls:
		assert.Fail(t, "nothing should sync without the repository list")
	default:
	}

	// A fury.yaml that cannot be applied is logged; the round goes on.
	inj.Arm(2)
	fs.SyncDue(t.Context())
	assert.True(t, fsLog.has(`msg="apply fury.yaml"`), "apply warning")
	<-gh.calls

	// Without fury.yaml the default interval applies: the repositories
	// synced just now are not due.
	dir, err := fsvc.ConfigDir(t.Context())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.FileName), []byte("bogus: 1\n"), 0o644))
	fs.SetSyncInterval(0)
	fs.SyncDue(t.Context())
	select {
	case <-gh.calls:
		assert.Fail(t, "nothing is due within the default interval")
	default:
	}
}

func TestEventsHeartbeat(t *testing.T) {
	s, _ := server.NewTestServer(t, nil)
	b := s.Events()
	ch := b.Subscribe()
	b.Publish()
	b.Publish() // already pending: dropped
	assert.Len(t, ch, 1, "pending notifications")
	b.Unsubscribe(ch)

	// A writer that cannot flush cannot stream.
	rec := &noFlush{header: http.Header{}}
	s.HandleEvents(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/events", nil))
	assert.Equal(t, 500, rec.code, "no flusher")

	srv := httptest.NewServer(s)
	defer srv.Close()
	s.SetPort(0)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/events", nil)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	buf := make([]byte, 4096)
	var got strings.Builder
	for !strings.Contains(got.String(), ": ping") {
		n, err := res.Body.Read(buf)
		require.NoError(t, err, "read: %v (%q)", err, got.String())
		got.Write(buf[:n])
	}
}

type noFlush struct {
	header http.Header
	code   int
}

func (w *noFlush) Header() http.Header { return w.header }

func (w *noFlush) Write(b []byte) (int, error) { return len(b), nil }

func (w *noFlush) WriteHeader(code int) { w.code = code }

func TestMain(m *testing.M) {
	// Fast timers so loops and heartbeats run within a test. They are set
	// before any test starts, so no goroutine reads them while they change.
	server.SetTimers(20 * time.Millisecond)
	os.Exit(m.Run())
}
