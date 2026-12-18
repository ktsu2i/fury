package service_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/service"
)

func TestUndoDatabaseFailures(t *testing.T) {
	exhaust(t, "Undo", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		a, b := f.task("a", "inbox", "type:bug"), f.task("b", "inbox")
		_, err := f.svc.Dismiss(f.ctx, []int64{a.Number, b.Number}, "dup", "me")
		f.must(err)
		_, err = f.svc.UpdateTask(f.ctx, a.Number, f.cfg, service.UpdateTaskInput{Priority: new("high")}, "me")
		f.must(err)
		return f, func() error {
			if _, err := f.svc.Undo(f.ctx, "me"); err != nil {
				return err
			}
			_, err := f.svc.Undo(f.ctx, "me")
			return err
		}
	})

	exhaust(t, "ToggleChecklist", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		tk := f.task("x", "inbox")
		return f, func() error { _, err := f.svc.ToggleChecklist(f.ctx, tk.Number, 1, true); return err }
	})
}

func TestToggleChecklistIndex(t *testing.T) {
	f := newFx(t)
	tk := f.task("x", "inbox")
	_, err := f.svc.ToggleChecklist(f.ctx, tk.Number, 5, true)
	assert.ErrorContains(t, err, "", "checklist index")
}

func TestUndoEdges(t *testing.T) {
	f := newFx(t)
	exec := func(q string, args ...any) {
		t.Helper()
		_, err := f.svc.DB().ExecContext(f.ctx, q, args...)
		require.NoError(t, err)
	}

	// An event from before batches existed is undone on its own.
	tk := f.task("x", "inbox")
	_, err := f.svc.Approve(f.ctx, []int64{tk.Number}, "me")
	require.NoError(t, err)
	exec(`UPDATE events SET batch = ''`)
	res, err := f.svc.Undo(f.ctx, "me")
	require.NoError(t, err, "legacy event: %v", res)
	assert.Len(t, res.Tasks, 1, "legacy event: %v %v", res, err)

	// The task moved on since the triage.
	_, err = f.svc.Approve(f.ctx, []int64{tk.Number}, "me")
	require.NoError(t, err)
	_, err = f.svc.Claim(f.ctx, service.ClaimOptions{TaskID: tk.Number, Agent: "a"})
	require.NoError(t, err)
	_, err = f.svc.Undo(f.ctx, "me")
	assert.ErrorContains(t, err, "changed since", "changed since")

	// Undo cannot reverse every transition (requeue out of in_progress).
	_, err = f.svc.Requeue(f.ctx, []int64{tk.Number}, "me")
	require.NoError(t, err)
	_, err = f.svc.Undo(f.ctx, "me")
	assert.ErrorContains(t, err, "cannot undo", "not reversible")

	// Corrupt payloads.
	exec(`UPDATE events SET payload = 'x' WHERE kind = 'status:requeue'`)
	_, err = f.svc.Undo(f.ctx, "me")
	assert.Error(t, err, "a corrupt status payload should fail")
	exec(`UPDATE events SET undone_at = 'x'`)
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{AddLabels: []string{"type:bug"}}, "me")
	require.NoError(t, err)
	exec(`UPDATE events SET payload = 'x' WHERE kind = 'meta'`)
	_, err = f.svc.Undo(f.ctx, "me")
	assert.Error(t, err, "a corrupt meta payload should fail")
}
