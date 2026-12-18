package service_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	_, err := f.svc.SyncPRs(f.ctx, gh, f.repo.ID, true)
	require.NoError(t, err)
	got, _ := f.svc.GetTask(f.ctx, a.Task.Number)
	assert.Equal(t, "in-review", got.Status, "a")
	got, _ = f.svc.GetTask(f.ctx, b.Task.Number)
	require.Equal(t, "in-progress", got.Status, "b with a live run: %s stalled=%v", got.Status, got.Stalled)
	assert.False(t, got.Stalled, "b with a live run: %s stalled", got.Status)
	// Requeued and claimed again, a's finished run is not live, but its
	// open PR keeps it from counting as stalled.
	_, err = f.svc.Requeue(f.ctx, []int64{a.Task.Number}, "me")
	require.NoError(t, err)
	again, err := f.svc.Claim(f.ctx, service.ClaimOptions{TaskID: a.Task.Number, Agent: "claude"})
	require.NoError(t, err)
	_, err = f.svc.FinishRun(f.ctx, again.Run.ID, "", "claude")
	require.NoError(t, err)
	got, _ = f.svc.GetTask(f.ctx, a.Task.Number)
	assert.False(t, got.Stalled, "a with an open PR should not be stalled: %+v", got)
	_, err = f.svc.SyncPRs(f.ctx, &fakeGH{err: errors.New("offline")}, f.repo.ID, false)
	assert.Error(t, err, "a fetch error should fail the sync")
}
