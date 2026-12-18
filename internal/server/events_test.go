package server

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/dbtest"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/store"
)

func TestSSEOnExternalWrite(t *testing.T) {
	s, svc := newTestServer(t, nil)
	seed(t, svc)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.watch(ctx)

	srv := httptest.NewServer(s)
	defer srv.Close()
	s.port = 0 // the test server picks its own port
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/events", nil)
	req.Host = strings.Replace(srv.Listener.Addr().String(), "127.0.0.1", "localhost", 1)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type %q", ct)
	}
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
				t.Fatalf("no %q", want)
			}
		}
	}
	waitFor("event: hello")
	time.Sleep(2 * watchInterval)

	// A write through a separate connection, as the CLI would make.
	other, err := store.Open(ctx, dbPath(t, svc))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if _, err := other.Exec(`UPDATE tasks SET title = 'changed' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	waitFor("event: change")
}

func dbPath(t *testing.T, svc *service.Service) string {
	t.Helper()
	var seq int
	var name, file string
	if err := svc.DB().QueryRow("PRAGMA database_list").Scan(&seq, &name, &file); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestSyncDue(t *testing.T) {
	s, svc := newTestServer(t, nil)
	seed(t, svc)
	gh := &countingGH{}
	s.gh = gh
	s.syncDue(context.Background())
	s.syncDue(context.Background())
	if gh.n != 1 {
		t.Errorf("second check within the interval should not sync: %d", gh.n)
	}
	s.sync.interval = time.Nanosecond
	s.syncDue(context.Background())
	if gh.n != 2 {
		t.Errorf("due repository should sync: %d", gh.n)
	}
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
	deadline := time.Now().Add(3 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestWatchErrors(t *testing.T) {
	db, inj := dbtest.Open(t)
	var log syncLog
	s := New(service.New(db), Options{Logger: slog.New(slog.NewTextHandler(&log, nil))})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.watch(ctx) // no connection with a canceled context
	if !log.has("level=ERROR msg=watch") {
		t.Errorf("log: %s", log.b.String())
	}

	ctx, cancel = context.WithCancel(context.Background())
	done := make(chan struct{})
	inj.Arm(2) // Conn takes no statement; the first poll fails
	go func() { s.watch(ctx); close(done) }()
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
	s, svc := newTestServer(t, nil)
	seed(t, svc)
	var log syncLog
	s.log = slog.New(slog.NewTextHandler(&log, nil))
	gh := &errGH{calls: make(chan struct{}, 1)}
	s.gh = gh
	s.sync.interval = time.Nanosecond

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()
	<-gh.calls
	<-gh.calls // a second tick
	waitUntil(t, "a sync warning", func() bool { return log.has("msg=\"pr sync\"") })
	cancel()
	<-done

	// No GitHub client: the loop does not start.
	s.gh = nil
	s.syncLoop(context.Background())

	// fury.yaml's interval applies when the server sets none.
	s.gh = gh
	s.sync.interval = 0
	s.syncDue(context.Background())

	select { // drop the call of the round above
	case <-gh.calls:
	default:
	}

	// A failing repository list skips the round.
	fs, _, inj := faultServer(t)
	fs.gh = gh
	fs.sync.interval = time.Nanosecond
	inj.Arm(1)
	fs.syncDue(context.Background())
	select {
	case <-gh.calls:
		t.Error("nothing should sync without the repository list")
	default:
	}
}

func TestEventsHeartbeat(t *testing.T) {
	s, _ := newTestServer(t, nil)
	b := s.events
	ch := b.subscribe()
	b.publish()
	b.publish() // already pending: dropped
	if len(ch) != 1 {
		t.Errorf("pending notifications: %d", len(ch))
	}
	b.unsubscribe(ch)

	// A writer that cannot flush cannot stream.
	rec := &noFlush{header: http.Header{}}
	s.handleEvents(rec, httptest.NewRequest("GET", "/api/events", nil))
	if rec.code != 500 {
		t.Errorf("no flusher: %d", rec.code)
	}

	srv := httptest.NewServer(s)
	defer srv.Close()
	s.port = 0
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/events", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	buf := make([]byte, 4096)
	var got strings.Builder
	for !strings.Contains(got.String(), ": ping") {
		n, err := res.Body.Read(buf)
		if err != nil {
			t.Fatalf("read: %v (%q)", err, got.String())
		}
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
	heartbeat = 20 * time.Millisecond
	watchInterval = 20 * time.Millisecond
	syncTick = 20 * time.Millisecond
	os.Exit(m.Run())
}
