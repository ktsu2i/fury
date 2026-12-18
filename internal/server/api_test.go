package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/dbtest"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeGH struct{ prs []github.PR }

func (f *fakeGH) FetchPRs(context.Context, string, string, github.FetchOptions) ([]github.PR, string, error) {
	return f.prs, "me", nil
}

const host = "127.0.0.1:4747"

func seed(t testing.TB, svc *service.Service) {
	t.Helper()
	ctx := context.Background()
	cfg, err := config.Parse([]byte(config.InitTemplate))
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.FileName), []byte(config.InitTemplate), 0o644))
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

func jsonBody(v any) *strings.Reader {
	b, _ := json.Marshal(v)
	return strings.NewReader(string(b))
}

func TestAPI(t *testing.T) {
	s, svc := newTestServer(t, nil)
	s.gh = &fakeGH{prs: []github.PR{{Number: 7, Title: "Fix", HeadRef: "fury/TASK-3-x", State: "open", CIState: "success", UpdatedAt: time.Now()}}}
	seed(t, svc)
	get := func(target string, out any) {
		t.Helper()
		if p, ok := out.(*service.Task); ok {
			*p = service.Task{}
		}
		rec := do(t, s, "GET", target, host, nil, nil)
		require.Equal(t, 200, rec.Code, "%s: %d %s", target, rec.Code, rec.Body)
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), out))
	}
	post := func(method, target string, body any) []byte {
		t.Helper()
		rec := do(t, s, method, target, host, jsonBody(body), map[string]string{"Origin": "http://" + host})
		require.Less(t, rec.Code, 300, "%s %s: %s", method, target, rec.Body)
		return rec.Body.Bytes()
	}

	var sb Sidebar
	get("/api/sidebar?repo=k/blog", &sb)
	require.Equal(t, 2, sb.Inbox, "sidebar: %+v", sb)
	require.Equal(t, 2, sb.Unseen, "sidebar: %+v", sb)
	require.Len(t, sb.Repositories, 1, "sidebar: %+v", sb)
	require.Len(t, sb.Views, 1, "sidebar: %+v", sb)
	assert.Equal(t, 2, sb.Views[0].Count, "sidebar: %+v", sb)

	var ts []service.Task
	get("/api/tasks?q=status:inbox&repo=blog", &ts)
	require.Len(t, ts, 2, "tasks")
	var cfg RepoConfig
	get("/api/config?repo=k/blog", &cfg)
	require.Len(t, cfg.Labels, 1, "config: %+v", cfg)
	assert.Equal(t, "medium", cfg.Priorities.Default, "config: %+v", cfg)

	post("POST", "/api/tasks/approve", IDsRequest{IDs: []string{"TASK-1", "TASK-2"}})
	var one service.Task
	get("/api/tasks/TASK-1", &one)
	assert.Equal(t, "todo", one.Status, "approve: %+v", one)
	// Undo reverts the whole batch.
	post("POST", "/api/undo", nil)
	get("/api/tasks/TASK-2", &one)
	assert.Equal(t, "inbox", one.Status, "undo: %+v", one)
	post("POST", "/api/tasks/dismiss", DismissRequest{IDs: []string{"TASK-2"}, Note: "not needed"})
	get("/api/tasks/TASK-2", &one)
	require.Equal(t, "dismissed", one.Status, "dismiss: %+v", one)
	assert.Len(t, one.Notes, 1, "dismiss: %+v", one)
	post("POST", "/api/undo", nil)
	get("/api/tasks/TASK-2", &one)
	require.Equal(t, "inbox", one.Status, "undo dismiss should remove the note: %+v", one)
	assert.Len(t, one.Notes, 0, "undo dismiss should remove the note: %+v", one)
	rec := do(t, s, "POST", "/api/undo", host, nil, nil)
	assert.Equal(t, 409, rec.Code, "nothing to undo")

	hi := "high"
	post("PATCH", "/api/tasks/TASK-1", UpdateTaskRequest{Priority: &hi, AddLabels: []string{"type:test"}})
	get("/api/tasks/TASK-1", &one)
	require.Equal(t, "high", one.Priority, "patch: %+v", one)
	require.Len(t, one.Labels, 1, "patch: %+v", one)
	assert.Equal(t, "type:test", one.Labels[0], "patch: %+v", one)
	post("POST", "/api/tasks/TASK-1/checklist", ChecklistRequest{Index: 1, Checked: true})
	get("/api/tasks/TASK-1", &one)
	assert.Equal(t, "- [ ] one\n- [x] two\n", one.Body, "checklist")
	post("POST", "/api/tasks/seen", SeenRequest{IDs: []string{"TASK-1"}, Seen: true})

	var res []service.SyncResult
	err := json.Unmarshal(post("POST", "/api/prs/sync", SyncRequest{}), &res)
	require.NoError(t, err, "sync: %+v", res)
	require.Len(t, res, 1, "sync: %+v %v", res, err)
	assert.Equal(t, 1, res[0].PRs, "sync: %+v %v", res, err)
	var prs []service.PullRequest
	get("/api/prs?repo=k/blog", &prs)
	require.Len(t, prs, 1, "prs")
	require.Equal(t, "needs_my_review", prs[0].Group, "prs: %+v", prs)
	assert.Equal(t, "TASK-3", prs[0].Tasks[0], "prs: %+v", prs)

	rec = do(t, s, "GET", "/api/tasks/TASK-99", host, nil, nil)
	assert.Equal(t, 404, rec.Code, "missing")
	rec = do(t, s, "POST", "/api/tasks/approve", host, strings.NewReader(`{"ids":["TASK-1"],"x":1}`), nil)
	assert.Equal(t, 400, rec.Code, "unknown field")
}

// faultServer is a seeded server on a fault-injecting database. TASK-3 is
// claimed and has an open PR.
func faultServer(t testing.TB) (*Server, *service.Service, *dbtest.Injector) {
	t.Helper()
	db, inj := dbtest.Open(t)
	svc := service.New(db)
	seed(t, svc)
	_, err := svc.Claim(context.Background(), service.ClaimOptions{TaskID: 3, Agent: "claude"})
	require.NoError(t, err)
	gh := &fakeGH{prs: []github.PR{{Number: 7, Title: "Fix", HeadRef: "fury/TASK-3-x", State: "open", CIState: "success", UpdatedAt: time.Now()}}}
	s := New(svc, Options{Port: 4747, GitHub: gh})
	_, err = s.SyncNow(context.Background(), "")
	require.NoError(t, err)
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
		_, err := svc.Approve(context.Background(), []int64{1}, "web")
		require.NoError(t, err)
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
		assert.Equal(t, c.want, rec.Code, "%s %s %s: %d, want %d (%s)", c.method, c.target, c.body, rec.Code, c.want, rec.Body)
	}

	// Without a GitHub client sync is unavailable.
	s.gh = nil
	rec := do(t, s, "POST", "/api/prs/sync", host, strings.NewReader(""), nil)
	assert.Equal(t, 502, rec.Code, "sync without GitHub")

	// A config without labels or views still returns lists.
	rec = do(t, s, "GET", "/api/config", host, nil, nil)
	require.Contains(t, rec.Body.String(), `"labels":[]`, "default config: %s", rec.Body)
	assert.Contains(t, rec.Body.String(), `"views":[]`, "default config: %s", rec.Body)

	// A second repository: views are listed once, a selected repository
	// skips the others, and a broken fury.yaml breaks only that repository.
	ctx := context.Background()
	other, err := svc.EnsureRepository(ctx, config.Repo{RemoteURL: "github.com/k/other", Owner: "k", Name: "other", Root: repoDir(t, config.InitTemplate)}, config.Default())
	require.NoError(t, err)
	var sb Sidebar
	_ = json.Unmarshal(do(t, s, "GET", "/api/sidebar", host, nil, nil).Body.Bytes(), &sb)
	require.Len(t, sb.Views, 1, "two repositories: %+v", sb)
	require.Len(t, sb.Repositories, 2, "two repositories: %+v", sb)
	assert.NotEqual(t, "", sb.LastSyncedAt, "two repositories: %+v", sb)
	require.NoError(t, os.WriteFile(filepath.Join(other.Path, config.FileName), []byte("bogus: 1\n"), 0o644))
	rec = do(t, s, "GET", "/api/sidebar?repo=k/blog", host, nil, nil)
	assert.Equal(t, 200, rec.Code, "sidebar with a broken fury.yaml elsewhere")
	rec = do(t, s, "GET", "/api/sidebar", host, nil, nil)
	assert.Equal(t, 200, rec.Code, "sidebar with a broken fury.yaml")
	rec = do(t, s, "GET", "/api/config?repo=k/other", host, nil, nil)
	assert.Equal(t, 400, rec.Code, "config of a broken fury.yaml")
	// PATCH needs the task's fury.yaml.
	tk, err := svc.CreateTask(ctx, other, config.Default(), service.CreateTaskInput{Title: "o"}, "me")
	require.NoError(t, err)
	rec = do(t, s, "PATCH", "/api/tasks/"+tk.ID, host, strings.NewReader("{}"), nil)
	assert.Equal(t, 400, rec.Code, "patch with a broken fury.yaml")
}

func repoDir(t *testing.T, yaml string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.FileName), []byte(yaml), 0o644))
	return dir
}
