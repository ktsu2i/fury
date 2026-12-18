package server

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/dbtest"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/store"
)

func (s *Server) AllowedOrigin(origin string) bool { return s.allowedOrigin(origin) }

// SetGitHub replaces the client the server syncs pull requests with.
func (s *Server) SetGitHub(gh service.PRFetcher) { s.gh = gh }

// SetPort sets the port the host check allows; 0 allows any.
func (s *Server) SetPort(port int) { s.port = port }

func (s *Server) SetLogger(l *slog.Logger) { s.log = l }

// SetSyncInterval overrides fury.yaml's pr_sync.interval; 0 uses it.
func (s *Server) SetSyncInterval(d time.Duration) { s.sync.interval = d }

func (s *Server) Watch(ctx context.Context) { s.watch(ctx) }

func (s *Server) SyncDue(ctx context.Context) { s.syncDue(ctx) }

func (s *Server) SyncLoop(ctx context.Context) { s.syncLoop(ctx) }

func (s *Server) HandleEvents(w http.ResponseWriter, r *http.Request) { s.handleEvents(w, r) }

// Broker fans change notifications out to the event streams.
type Broker = broker

func (s *Server) Events() *Broker { return s.events }

func (b *broker) Subscribe() chan struct{} { return b.subscribe() }

func (b *broker) Unsubscribe(ch chan struct{}) { b.unsubscribe(ch) }

func (b *broker) Publish() { b.publish() }

// WatchInterval is how often the server polls the database for changes.
func WatchInterval() time.Duration { return watchInterval }

// SetTimers sets the heartbeat, watch and sync timers. Call it before any
// server runs, so no goroutine reads them while they change.
func SetTimers(d time.Duration) { heartbeat, watchInterval, syncTick = d, d, d }

// FakeGH serves a fixed list of pull requests.
type FakeGH struct{ PRs []github.PR }

func (f *FakeGH) FetchPRs(context.Context, string, string, github.FetchOptions) ([]github.PR, string, error) {
	return f.PRs, "me", nil
}

func NewTestServer(t *testing.T, static fstest.MapFS) (*Server, *service.Service) {
	t.Helper()
	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "fury.db"))
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	svc := service.New(db)
	opts := Options{Port: 4747}
	if static != nil {
		opts.Static = static
	}
	return New(svc, opts), svc
}

func Seed(t testing.TB, svc *service.Service) {
	t.Helper()
	ctx := t.Context()
	cfg, err := config.Parse([]byte(config.InitTemplate))
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.FileName), []byte(config.InitTemplate), 0o644))
	require.NoError(t, svc.SetConfigDir(ctx, dir))
	repo, err := svc.EnsureRepository(ctx, config.Repo{RemoteURL: "github.com/k/blog", Owner: "k", Name: "blog", Root: dir}, cfg)
	require.NoError(t, err)
	for _, in := range []service.CreateTaskInput{
		{Title: "Refresh token", Labels: []string{"type:bug"}, Body: "- [ ] one\n- [ ] two\n"},
		{Title: "RSS", Priority: "high"},
		{Title: "Todo one", Status: "todo"},
	} {
		_, err := svc.CreateTask(ctx, repo, cfg, in, "scout")
		require.NoError(t, err)
	}
}

// FaultServer is a seeded server on a fault-injecting database. TASK-3 is
// claimed and has an open PR.
func FaultServer(t testing.TB) (*Server, *service.Service, *dbtest.Injector) {
	t.Helper()
	db, inj := dbtest.Open(t)
	svc := service.New(db)
	Seed(t, svc)
	_, err := svc.Claim(t.Context(), service.ClaimOptions{TaskID: 3, Agent: "claude"})
	require.NoError(t, err)
	gh := &FakeGH{PRs: []github.PR{{Number: 7, Title: "Fix", HeadRef: "fury/TASK-3-x", State: "open", CIState: "success", UpdatedAt: time.Now()}}}
	s := New(svc, Options{Port: 4747, GitHub: gh})
	_, err = s.SyncNow(t.Context(), "")
	require.NoError(t, err)
	return s, svc, inj
}
