package service_test

import (
	"errors"
	"testing"

	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
)

func TestPRSyncDatabaseFailures(t *testing.T) {
	exhaust(t, "SyncPRs", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		merged, closed := f.claimed("merged"), f.claimed("closed")
		_, err := f.svc.SyncPRs(f.ctx, &fakeGH{prs: []github.PR{pr(2, "open", closed.Run.Branch, "")}}, f.repo.ID, true)
		f.must(err)
		gh := &fakeGH{prs: []github.PR{
			pr(1, "merged", "x", "Task-ID: "+merged.Task.ID),
			pr(2, "closed", closed.Run.Branch, ""),
		}}
		return f, func() error { _, err := f.svc.SyncPRs(f.ctx, gh, f.repo.ID, false); return err }
	})
}

func TestSyncPRsEdges(t *testing.T) {
	f := newFx(t)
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
}
