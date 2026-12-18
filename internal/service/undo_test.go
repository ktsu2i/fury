package service_test

import (
	"testing"

	"github.com/ktsu2i/fury/internal/service"
)

func TestUndoDatabaseFailures(t *testing.T) {
	exhaust(t, "Undo", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		a, b := f.task("a", "inbox", "type:bug"), f.task("b", "inbox")
		_, err := f.svc.Dismiss(f.ctx, []int64{a.Number, b.Number}, "dup", "me")
		f.must(err)
		_, err = f.svc.UpdateTask(f.ctx, a.Number, f.cfg, service.UpdateTaskInput{Priority: ptr("high")}, "me")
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
	wantErr(t, "checklist index", err, "")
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
