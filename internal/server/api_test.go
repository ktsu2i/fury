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
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, config.FileName), []byte(config.InitTemplate), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := svc.EnsureRepository(ctx, config.Repo{RemoteURL: "github.com/k/blog", Owner: "k", Name: "blog", Root: dir}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []service.CreateTaskInput{
		{Title: "Refresh token", Labels: []string{"type:bug"}, Body: "- [ ] one\n- [ ] two\n"},
		{Title: "RSS", Priority: "high"},
		{Title: "Todo one", Status: "todo"},
	} {
		if _, err := svc.CreateTask(ctx, repo, cfg, in, "scout"); err != nil {
			t.Fatal(err)
		}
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
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", target, rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
	post := func(method, target string, body any) []byte {
		t.Helper()
		rec := do(t, s, method, target, host, jsonBody(body), map[string]string{"Origin": "http://" + host})
		if rec.Code >= 300 {
			t.Fatalf("%s %s: %d %s", method, target, rec.Code, rec.Body)
		}
		return rec.Body.Bytes()
	}

	var sb Sidebar
	get("/api/sidebar?repo=k/blog", &sb)
	if sb.Inbox != 2 || sb.Unseen != 2 || len(sb.Repositories) != 1 || len(sb.Views) != 1 || sb.Views[0].Count != 2 {
		t.Errorf("sidebar: %+v", sb)
	}

	var ts []service.Task
	get("/api/tasks?q=status:inbox&repo=blog", &ts)
	if len(ts) != 2 {
		t.Fatalf("tasks: %+v", ts)
	}
	var cfg RepoConfig
	get("/api/config?repo=k/blog", &cfg)
	if len(cfg.Labels) != 1 || cfg.Priorities.Default != "medium" {
		t.Errorf("config: %+v", cfg)
	}

	post("POST", "/api/tasks/approve", IDsRequest{IDs: []string{"TASK-1", "TASK-2"}})
	var one service.Task
	get("/api/tasks/TASK-1", &one)
	if one.Status != "todo" {
		t.Errorf("approve: %+v", one)
	}
	// Undo reverts the whole batch.
	post("POST", "/api/undo", nil)
	get("/api/tasks/TASK-2", &one)
	if one.Status != "inbox" {
		t.Errorf("undo: %+v", one)
	}
	post("POST", "/api/tasks/dismiss", DismissRequest{IDs: []string{"TASK-2"}, Note: "not needed"})
	get("/api/tasks/TASK-2", &one)
	if one.Status != "dismissed" || len(one.Notes) != 1 {
		t.Errorf("dismiss: %+v", one)
	}
	post("POST", "/api/undo", nil)
	get("/api/tasks/TASK-2", &one)
	if one.Status != "inbox" || len(one.Notes) != 0 {
		t.Errorf("undo dismiss should remove the note: %+v", one)
	}
	if rec := do(t, s, "POST", "/api/undo", host, nil, nil); rec.Code != 409 {
		t.Errorf("nothing to undo: %d", rec.Code)
	}

	hi := "high"
	post("PATCH", "/api/tasks/TASK-1", UpdateTaskRequest{Priority: &hi, AddLabels: []string{"type:test"}})
	get("/api/tasks/TASK-1", &one)
	if one.Priority != "high" || len(one.Labels) != 1 || one.Labels[0] != "type:test" {
		t.Errorf("patch: %+v", one)
	}
	post("POST", "/api/tasks/TASK-1/checklist", ChecklistRequest{Index: 1, Checked: true})
	get("/api/tasks/TASK-1", &one)
	if one.Body != "- [ ] one\n- [x] two\n" {
		t.Errorf("checklist: %q", one.Body)
	}
	post("POST", "/api/tasks/seen", SeenRequest{IDs: []string{"TASK-1"}, Seen: true})

	var res []service.SyncResult
	if err := json.Unmarshal(post("POST", "/api/prs/sync", SyncRequest{}), &res); err != nil || len(res) != 1 || res[0].PRs != 1 {
		t.Errorf("sync: %+v %v", res, err)
	}
	var prs []service.PullRequest
	get("/api/prs?repo=k/blog", &prs)
	if len(prs) != 1 || prs[0].Group != "needs_my_review" || prs[0].Tasks[0] != "TASK-3" {
		t.Errorf("prs: %+v", prs)
	}

	if rec := do(t, s, "GET", "/api/tasks/TASK-99", host, nil, nil); rec.Code != 404 {
		t.Errorf("missing: %d", rec.Code)
	}
	if rec := do(t, s, "POST", "/api/tasks/approve", host, strings.NewReader(`{"ids":["TASK-1"],"x":1}`), nil); rec.Code != 400 {
		t.Errorf("unknown field: %d", rec.Code)
	}
}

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
