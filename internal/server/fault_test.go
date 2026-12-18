package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/dbtest"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
)

// faultServer is a seeded server on a fault-injecting database. TASK-3 is
// claimed and has an open PR.
func faultServer(t testing.TB) (*Server, *service.Service, *dbtest.Injector) {
	t.Helper()
	db, inj := dbtest.Open(t)
	svc := service.New(db)
	seed(t, svc)
	if _, err := svc.Claim(context.Background(), service.ClaimOptions{TaskID: 3, Agent: "claude"}); err != nil {
		t.Fatal(err)
	}
	gh := &fakeGH{prs: []github.PR{{Number: 7, Title: "Fix", HeadRef: "fury/TASK-3-x", State: "open", CIState: "success", UpdatedAt: time.Now()}}}
	s := New(svc, Options{Port: 4747, GitHub: gh})
	if _, err := s.SyncNow(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	return s, svc, inj
}

type apiCall struct {
	method, target string
	body           any
	prepare        func(t testing.TB, s *Server, svc *service.Service)
	check          func(rec *httptest.ResponseRecorder) error
}

func (c apiCall) run(t *testing.T, s *Server) error {
	var body *strings.Reader
	if c.body != nil {
		body = jsonBody(c.body)
	} else {
		body = strings.NewReader("")
	}
	rec := do(t, s, c.method, c.target, host, body, nil)
	if rec.Code >= 300 {
		return fmt.Errorf("%d %s", rec.Code, rec.Body)
	}
	if c.check != nil {
		return c.check(rec)
	}
	return nil
}

func TestAPIDatabaseFailures(t *testing.T) {
	viewCount := func(rec *httptest.ResponseRecorder) error {
		var sb Sidebar
		_ = json.Unmarshal(rec.Body.Bytes(), &sb)
		if len(sb.Views) != 1 || sb.Views[0].Count != 2 {
			return fmt.Errorf("view counts: %+v", sb.Views)
		}
		return nil
	}
	approve := func(t testing.TB, s *Server, svc *service.Service) {
		if _, err := svc.Approve(context.Background(), []int64{1}, "web"); err != nil {
			t.Fatal(err)
		}
	}
	calls := []apiCall{
		{method: "GET", target: "/api/sidebar", check: viewCount},
		{method: "GET", target: "/api/sidebar?repo=k/blog", check: viewCount},
		{method: "GET", target: "/api/config?repo=k/blog"},
		{method: "GET", target: "/api/tasks?repo=k/blog&closed=1&limit=5"},
		{method: "GET", target: "/api/tasks/TASK-3"},
		{method: "PATCH", target: "/api/tasks/TASK-1", body: UpdateTaskRequest{AddLabels: []string{"type:test"}}},
		{method: "POST", target: "/api/tasks/TASK-1/checklist", body: ChecklistRequest{Index: 0, Checked: true}},
		{method: "POST", target: "/api/tasks/approve", body: IDsRequest{IDs: []string{"TASK-1"}}},
		{method: "POST", target: "/api/tasks/dismiss", body: DismissRequest{IDs: []string{"TASK-1"}, Note: "no"}},
		{method: "POST", target: "/api/tasks/requeue", body: IDsRequest{IDs: []string{"TASK-3"}}},
		{method: "POST", target: "/api/tasks/seen", body: SeenRequest{IDs: []string{"TASK-1"}, Seen: true}},
		{method: "POST", target: "/api/undo", prepare: approve},
		{method: "GET", target: "/api/prs?repo=k/blog&group=review"},
		{method: "POST", target: "/api/prs/sync", body: SyncRequest{Repo: "k/blog"}},
		{method: "POST", target: "/api/prs/sync"},
	}
	for _, c := range calls {
		t.Run(c.method+" "+c.target, func(t *testing.T) {
			dbtest.Exhaust(t, func(tb testing.TB) (*dbtest.Injector, func() error) {
				s, svc, inj := faultServer(tb)
				if c.prepare != nil {
					c.prepare(tb, s, svc)
				}
				return inj, func() error { return c.run(t, s) }
			})
		})
	}
}

func TestAPIRequestErrors(t *testing.T) {
	s, svc, _ := faultServer(t)
	for _, c := range []struct {
		method, target, body string
		want                 int
	}{
		{"GET", "/api/sidebar?repo=nope", "", 404},
		{"GET", "/api/config?repo=nope", "", 404},
		{"GET", "/api/tasks?repo=nope", "", 404},
		{"GET", "/api/tasks?q=status:", "", 400},
		{"GET", "/api/tasks/x", "", 400},
		{"PATCH", "/api/tasks/x", "{}", 400},
		{"PATCH", "/api/tasks/TASK-1", "{", 400},
		{"PATCH", "/api/tasks/TASK-99", "{}", 404},
		{"PATCH", "/api/tasks/TASK-1", `{"priority":"urgent"}`, 400},
		{"POST", "/api/tasks/x/checklist", "{}", 400},
		{"POST", "/api/tasks/TASK-1/checklist", "{", 400},
		{"POST", "/api/tasks/TASK-1/checklist", `{"index":9}`, 400},
		{"POST", "/api/tasks/approve", "{", 400},
		{"POST", "/api/tasks/approve", `{"ids":["x"]}`, 400},
		{"POST", "/api/tasks/dismiss", "{", 400},
		{"POST", "/api/tasks/requeue", "{", 400},
		{"POST", "/api/tasks/requeue", `{"ids":["TASK-1"]}`, 400},
		{"POST", "/api/tasks/seen", "{", 400},
		{"POST", "/api/tasks/seen", `{"ids":["x"]}`, 400},
		{"POST", "/api/tasks/seen", `{"ids":["TASK-99"]}`, 404},
		{"GET", "/api/prs?repo=nope", "", 404},
		{"GET", "/api/prs?group=bogus", "", 400},
		{"POST", "/api/prs/sync", "{", 400},
		{"POST", "/api/prs/sync", `{"repo":"nope"}`, 502},
	} {
		rec := do(t, s, c.method, c.target, host, strings.NewReader(c.body), nil)
		if rec.Code != c.want {
			t.Errorf("%s %s %s: %d, want %d (%s)", c.method, c.target, c.body, rec.Code, c.want, rec.Body)
		}
	}

	// Without a GitHub client sync is unavailable.
	s.gh = nil
	if rec := do(t, s, "POST", "/api/prs/sync", host, strings.NewReader(""), nil); rec.Code != 502 {
		t.Errorf("sync without GitHub: %d", rec.Code)
	}

	// A config without labels or views still returns lists.
	rec := do(t, s, "GET", "/api/config", host, nil, nil)
	if !strings.Contains(rec.Body.String(), `"labels":[]`) || !strings.Contains(rec.Body.String(), `"views":[]`) {
		t.Errorf("default config: %s", rec.Body)
	}

	// A second repository: views are listed once, a selected repository
	// skips the others, and a broken fury.yaml breaks only that repository.
	ctx := context.Background()
	other, err := svc.EnsureRepository(ctx, config.Repo{RemoteURL: "github.com/k/other", Owner: "k", Name: "other", Root: repoDir(t, config.InitTemplate)}, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	var sb Sidebar
	_ = json.Unmarshal(do(t, s, "GET", "/api/sidebar", host, nil, nil).Body.Bytes(), &sb)
	if len(sb.Views) != 1 || len(sb.Repositories) != 2 || sb.LastSyncedAt == "" {
		t.Errorf("two repositories: %+v", sb)
	}
	if err := os.WriteFile(filepath.Join(other.Path, config.FileName), []byte("bogus: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rec := do(t, s, "GET", "/api/sidebar?repo=k/blog", host, nil, nil); rec.Code != 200 {
		t.Errorf("sidebar with a broken fury.yaml elsewhere: %d", rec.Code)
	}
	if rec := do(t, s, "GET", "/api/sidebar", host, nil, nil); rec.Code != 200 {
		t.Errorf("sidebar with a broken fury.yaml: %d", rec.Code)
	}
	if rec := do(t, s, "GET", "/api/config?repo=k/other", host, nil, nil); rec.Code != 400 {
		t.Errorf("config of a broken fury.yaml: %d", rec.Code)
	}
	// PATCH needs the task's fury.yaml.
	tk, err := svc.CreateTask(ctx, other, config.Default(), service.CreateTaskInput{Title: "o"}, "me")
	if err != nil {
		t.Fatal(err)
	}
	if rec := do(t, s, "PATCH", "/api/tasks/"+tk.ID, host, strings.NewReader("{}"), nil); rec.Code != 400 {
		t.Errorf("patch with a broken fury.yaml: %d", rec.Code)
	}
}

func repoDir(t *testing.T, yaml string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, config.FileName), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestOrigin(t *testing.T) {
	s := New(nil, Options{Port: 4747})
	if s.allowedOrigin("https://127.0.0.1:4747") || !s.allowedOrigin("http://127.0.0.1:4747") {
		t.Error("only http origins on an allowed host pass")
	}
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

func (w *noFlush) Header() http.Header         { return w.header }
func (w *noFlush) Write(b []byte) (int, error) { return len(b), nil }
func (w *noFlush) WriteHeader(code int)        { w.code = code }
