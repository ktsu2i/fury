package service_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
)

func wantErr(t *testing.T, name string, err error, sub string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), sub) {
		t.Errorf("%s: got %v, want an error containing %q", name, err, sub)
	}
}

func TestTaskValidation(t *testing.T) {
	f := newFx(t)
	str := func(s string) *string { return &s }
	_, err := f.svc.CreateTask(f.ctx, f.repo, f.cfg, service.CreateTaskInput{Title: " "}, "me")
	wantErr(t, "empty title", err, "title is required")
	_, err = f.svc.CreateTask(f.ctx, f.repo, f.cfg, service.CreateTaskInput{Title: "x", Status: "bogus"}, "me")
	wantErr(t, "bad status", err, "unknown status")
	_, err = f.svc.CreateTask(f.ctx, f.repo, f.cfg, service.CreateTaskInput{Title: "x", Labels: []string{"nocolon", "type:nope", "area:ui", "area:api"}}, "me")
	wantErr(t, "bad labels", err, "invalid label")
	wantErr(t, "single group", err, "allows only one value")

	f.cfg.Template = "## Template"
	tk, err := f.svc.CreateTask(f.ctx, f.repo, f.cfg, service.CreateTaskInput{Title: "x"}, "me")
	if err != nil || tk.Body != "## Template" {
		t.Errorf("template body: %q %v", tk.Body, err)
	}

	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Title: str(" ")}, "me")
	wantErr(t, "empty title", err, "must not be empty")
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Priority: str("urgent")}, "me")
	wantErr(t, "bad priority", err, "unknown priority")
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{RemoveLabels: []string{"bad"}}, "me")
	wantErr(t, "bad remove", err, "invalid label")
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{AddLabels: []string{"bad"}}, "me")
	wantErr(t, "bad add", err, "invalid label")
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Labels: &[]string{"area:ui", "area:api"}}, "me")
	wantErr(t, "two single values", err, "allows only one value")
	if _, err := f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{AddLabels: []string{"area:ui"}}, "me"); err != nil {
		t.Fatal(err)
	}
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Labels: &[]string{"area:ui", "area:api"}}, "me")
	wantErr(t, "second single value", err, "allows only one value")

	got, err := f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Labels: &[]string{"type:bug", "type:feature"}, RemoveLabels: []string{"type:feature"}}, "me")
	if err != nil || strings.Join(got.Labels, ",") != "type:bug" {
		t.Errorf("replace and remove labels: %v %v", got.Labels, err)
	}
	// An old label survives even after fury.yaml dropped it; checkSingle
	// skips labels it cannot parse.
	if _, err := f.svc.DB().ExecContext(f.ctx, `INSERT INTO task_labels (task_id, group_name, value) VALUES (?, 'old', 'x')`, tk.Number); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Labels: &[]string{"old:x", "junk"}}, "me"); err == nil {
		t.Error("an unparsable new label should fail")
	}

	_, err = f.svc.AppendNote(f.ctx, tk.Number, " ", "me")
	wantErr(t, "empty note", err, "must not be empty")
	_, err = f.svc.AppendNote(f.ctx, 999, "n", "me")
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("note on missing task: %v", err)
	}
	_, err = f.svc.ToggleChecklist(f.ctx, tk.Number, 5, true)
	wantErr(t, "checklist index", err, "")
}

func TestListOptions(t *testing.T) {
	f := newFx(t)
	empty, err := f.svc.ListTasks(f.ctx, service.ListOptions{})
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("empty list: %#v %v", empty, err)
	}
	a := f.task("a", "inbox")
	f.task("b", "inbox")
	got, err := f.svc.ListTasks(f.ctx, service.ListOptions{RepositoryID: f.repo.ID, Query: "repo:k/r", Sort: service.SortUpdated, Limit: 1})
	if err != nil || len(got) != 1 {
		t.Errorf("updated sort with limit: %v %v", got, err)
	}
	if _, err := f.svc.ListTasks(f.ctx, service.ListOptions{Query: "status:"}); err == nil {
		t.Error("an unparsable query should fail")
	}
	if _, err := f.svc.ListTasks(f.ctx, service.ListOptions{Query: "updated:>soon"}); err == nil {
		t.Error("a query that does not compile should fail")
	}
	if _, err := f.svc.ListTasks(f.ctx, service.ListOptions{Where: "t.id = ?", Args: []any{a.Number}}); err != nil {
		t.Error(err)
	}
	if ids, err := service.ParseIDs([]string{"TASK-1, 2"}); err != nil || len(ids) != 2 {
		t.Errorf("ParseIDs: %v %v", ids, err)
	}
	if _, err := service.ParseIDs([]string{"x"}); err == nil {
		t.Error("ParseIDs should reject x")
	}
}

func TestRepositories(t *testing.T) {
	f := newFx(t)
	if _, err := f.svc.FindRepository(f.ctx, "nope"); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("unknown name: %v", err)
	}
	if _, err := f.svc.EnsureRepository(f.ctx, config.Repo{RemoteURL: "github.com/o/r", Owner: "o", Name: "r"}, f.cfg); err != nil {
		t.Fatal(err)
	}
	_, err := f.svc.FindRepository(f.ctx, "r")
	wantErr(t, "ambiguous", err, "ambiguous")

	if cfg, err := f.svc.RepoConfig(service.Repository{}); err != nil || cfg.Priorities.Default != "medium" {
		t.Errorf("no path: %v", err)
	}
	if _, err := f.svc.RepoConfig(service.Repository{Path: filepath.Join(t.TempDir(), "gone")}); err != nil {
		t.Errorf("missing checkout: %v", err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, config.FileName), []byte("priorities:\n  values: [p1]\n  default: p1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if cfg, err := f.svc.RepoConfig(service.Repository{Path: dir}); err != nil || cfg.Priorities.Default != "p1" {
		t.Errorf("fury.yaml: %+v %v", cfg, err)
	}
}

func TestTriageEdges(t *testing.T) {
	f := newFx(t)
	if _, err := f.svc.Approve(f.ctx, nil, "me"); err == nil {
		t.Error("no ids should fail")
	}
	todo, inbox := f.task("t", "todo"), f.task("i", "inbox")
	// Approving a todo task is a no-op; requeueing an inbox task is not allowed.
	if _, err := f.svc.Approve(f.ctx, []int64{todo.Number, inbox.Number}, "me"); err != nil {
		t.Error(err)
	}
	_, err := f.svc.Requeue(f.ctx, []int64{f.task("x", "inbox").Number}, "me")
	wantErr(t, "requeue inbox", err, "cannot requeue")
	if n, err := f.svc.MarkSeen(f.ctx, nil, true); n != 0 || err != nil {
		t.Errorf("MarkSeen none: %d %v", n, err)
	}
	if n, err := f.svc.MarkSeen(f.ctx, []int64{todo.Number}, false); n != 1 || err != nil {
		t.Errorf("MarkSeen unread: %d %v", n, err)
	}
}

func TestRunEdges(t *testing.T) {
	f := newFx(t)
	if _, err := f.svc.Claim(f.ctx, service.ClaimOptions{}); err == nil {
		t.Error("claim without agent should fail")
	}
	if got := service.BranchName(7, strings.Repeat("word ", 20)); len(got) > len("fury/TASK-7-")+40 || strings.HasSuffix(got, "-") {
		t.Errorf("long branch name: %q", got)
	}
	if got := service.BranchName(7, "日本語"); got != "fury/TASK-7" {
		t.Errorf("non-ASCII title: %q", got)
	}
	if _, err := f.svc.ResolveRun(f.ctx, "TASK-x"); err == nil {
		t.Error("bad task ref should fail")
	}
	if _, err := f.svc.ResolveRun(f.ctx, "abc"); err == nil {
		t.Error("bad run ref should fail")
	}
	c := f.claimed("x")
	if r, err := f.svc.ResolveRun(f.ctx, "#1"); err != nil || r.ID != c.Run.ID {
		t.Errorf("#1: %v %v", r, err)
	}
	if _, err := f.svc.FinishRun(f.ctx, c.Run.ID, "", "claude"); err != nil {
		t.Fatal(err)
	}
	_, err := f.svc.UpdateRun(f.ctx, c.Run.ID, service.UpdateRunInput{})
	wantErr(t, "update finished run", err, "not running")
}

func TestPREdges(t *testing.T) {
	f := newFx(t)
	prs, err := f.svc.ListPRs(f.ctx, service.PRListOptions{})
	if err != nil || len(prs) != 0 {
		t.Errorf("no PRs: %v %v", prs, err)
	}
	a, b := f.claimed("a"), f.claimed("b")
	gh := &fakeGH{prs: []github.PR{ // newest first
		pr(4, "closed", "x", "Task-ID: TASK-99"),
		pr(3, "weird", b.Run.Branch, ""),  // unknown state: nothing moves
		pr(2, "closed", a.Run.Branch, ""), // a still has an open PR: stays
		pr(1, "open", a.Run.Branch, ""),
	}}
	if _, err := f.svc.SyncPRs(f.ctx, gh, f.repo.ID, true); err != nil {
		t.Fatal(err)
	}
	got, _ := f.svc.GetTask(f.ctx, a.Task.Number)
	if got.Status != "in-review" {
		t.Errorf("a: %s", got.Status)
	}
	got, _ = f.svc.GetTask(f.ctx, b.Task.Number)
	if got.Status != "in-progress" || got.Stalled {
		t.Errorf("b with a live run: %s stalled=%v", got.Status, got.Stalled)
	}
	// Requeued and claimed again, a's finished run is not live, but its
	// open PR keeps it from counting as stalled.
	if _, err := f.svc.Requeue(f.ctx, []int64{a.Task.Number}, "me"); err != nil {
		t.Fatal(err)
	}
	again, err := f.svc.Claim(f.ctx, service.ClaimOptions{TaskID: a.Task.Number, Agent: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.FinishRun(f.ctx, again.Run.ID, "", "claude"); err != nil {
		t.Fatal(err)
	}
	if got, _ = f.svc.GetTask(f.ctx, a.Task.Number); got.Stalled {
		t.Errorf("a with an open PR should not be stalled: %+v", got)
	}
	if _, err := f.svc.SyncPRs(f.ctx, &fakeGH{err: errors.New("offline")}, f.repo.ID, false); err == nil {
		t.Error("a fetch error should fail the sync")
	}
	prs, err = f.svc.ListPRs(f.ctx, service.PRListOptions{Groups: []domain.PRGroup{domain.GroupClosed, domain.GroupReadyToMerge}, Limit: 1})
	if err != nil || len(prs) != 1 {
		t.Errorf("closed + ready, limit 1: %v %v", prs, err)
	}
	for in, want := range map[string]domain.PRGroup{
		"ready": domain.GroupReadyToMerge, "needs-review": domain.GroupNeedsMyReview, "fixes": domain.GroupNeedsFixes,
		"ci": domain.GroupWaitingForCI, "draft": domain.GroupDraft, "merged": domain.GroupMerged, "closed": domain.GroupClosed,
	} {
		if g, err := service.ParsePRGroup(in); g != want || err != nil {
			t.Errorf("ParsePRGroup(%q) = %v %v", in, g, err)
		}
	}
	if _, err := service.ParsePRGroup("x"); err == nil {
		t.Error("unknown group should fail")
	}
}

func TestUndoEdges(t *testing.T) {
	f := newFx(t)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := f.svc.DB().ExecContext(f.ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}

	// An event from before batches existed is undone on its own.
	tk := f.task("x", "inbox")
	if _, err := f.svc.Approve(f.ctx, []int64{tk.Number}, "me"); err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE events SET batch = ''`)
	if res, err := f.svc.Undo(f.ctx, "me"); err != nil || len(res.Tasks) != 1 {
		t.Errorf("legacy event: %v %v", res, err)
	}

	// The task moved on since the triage.
	if _, err := f.svc.Approve(f.ctx, []int64{tk.Number}, "me"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Claim(f.ctx, service.ClaimOptions{TaskID: tk.Number, Agent: "a"}); err != nil {
		t.Fatal(err)
	}
	_, err := f.svc.Undo(f.ctx, "me")
	wantErr(t, "changed since", err, "changed since")

	// Undo cannot reverse every transition (requeue out of in_progress).
	if _, err := f.svc.Requeue(f.ctx, []int64{tk.Number}, "me"); err != nil {
		t.Fatal(err)
	}
	_, err = f.svc.Undo(f.ctx, "me")
	wantErr(t, "not reversible", err, "cannot undo")

	// Corrupt payloads.
	exec(`UPDATE events SET payload = 'x' WHERE kind = 'status:requeue'`)
	if _, err := f.svc.Undo(f.ctx, "me"); err == nil {
		t.Error("a corrupt status payload should fail")
	}
	exec(`UPDATE events SET undone_at = 'x'`)
	if _, err := f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{AddLabels: []string{"type:bug"}}, "me"); err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE events SET payload = 'x' WHERE kind = 'meta'`)
	if _, err := f.svc.Undo(f.ctx, "me"); err == nil {
		t.Error("a corrupt meta payload should fail")
	}
}
