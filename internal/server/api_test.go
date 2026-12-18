package server

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
)

type fakeGH struct{ prs []github.PR }

func (f *fakeGH) FetchPRs(context.Context, string, string, github.FetchOptions) ([]github.PR, string, error) {
	return f.prs, "me", nil
}

const host = "127.0.0.1:4747"

func seed(t *testing.T, svc *service.Service) {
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
