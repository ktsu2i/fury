package service_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ktsu2i/fury/internal/service"
)

func TestEditDatabaseFailures(t *testing.T) {
	exhaust(t, "UpdateTask", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		tk := f.task("x", "inbox")
		return f, func() error {
			_, err := f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Title: ptr("y"), AddLabels: []string{"area:ui"}}, "me")
			return err
		}
	})

	exhaust(t, "AppendNote", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		tk := f.task("x", "inbox")
		return f, func() error { _, err := f.svc.AppendNote(f.ctx, tk.Number, "n", "me"); return err }
	})
}

func TestUpdateTaskValidation(t *testing.T) {
	f := newFx(t)
	tk := f.task("x", "inbox")
	var err error
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Title: ptr(" ")}, "me")
	wantErr(t, "empty title", err, "must not be empty")
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Priority: ptr("urgent")}, "me")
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
}

func TestAppendNoteValidation(t *testing.T) {
	f := newFx(t)
	tk := f.task("x", "inbox")
	_, err := f.svc.AppendNote(f.ctx, tk.Number, " ", "me")
	wantErr(t, "empty note", err, "must not be empty")
	_, err = f.svc.AppendNote(f.ctx, 999, "n", "me")
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("note on missing task: %v", err)
	}
}
