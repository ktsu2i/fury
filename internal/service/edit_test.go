package service_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/service"
)

func TestEditDatabaseFailures(t *testing.T) {
	exhaust(t, "UpdateTask", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		tk := f.task("x", "inbox")
		return f, func() error {
			_, err := f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Title: new("y"), AddLabels: []string{"area:ui"}}, "me")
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
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Title: new(" ")}, "me")
	assert.ErrorContains(t, err, "must not be empty", "empty title")
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Priority: new("urgent")}, "me")
	assert.ErrorContains(t, err, "unknown priority", "bad priority")
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{RemoveLabels: []string{"bad"}}, "me")
	assert.ErrorContains(t, err, "invalid label", "bad remove")
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{AddLabels: []string{"bad"}}, "me")
	assert.ErrorContains(t, err, "invalid label", "bad add")
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Labels: &[]string{"area:ui", "area:api"}}, "me")
	assert.ErrorContains(t, err, "allows only one value", "two single values")
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{AddLabels: []string{"area:ui"}}, "me")
	require.NoError(t, err)
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Labels: &[]string{"area:ui", "area:api"}}, "me")
	assert.ErrorContains(t, err, "allows only one value", "second single value")

	got, err := f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Labels: &[]string{"type:bug", "type:feature"}, RemoveLabels: []string{"type:feature"}}, "me")
	require.NoError(t, err, "replace and remove labels: %v", got.Labels)
	assert.Equal(t, "type:bug", strings.Join(got.Labels, ","), "replace and remove labels: %v %v", got.Labels, err)
	// An old label survives even after fury.yaml dropped it; checkSingle
	// skips labels it cannot parse.
	_, err = f.svc.DB().ExecContext(f.ctx, `INSERT INTO task_labels (task_id, group_name, value) VALUES (?, 'old', 'x')`, tk.Number)
	require.NoError(t, err)
	_, err = f.svc.UpdateTask(f.ctx, tk.Number, f.cfg, service.UpdateTaskInput{Labels: &[]string{"old:x", "junk"}}, "me")
	assert.Error(t, err, "an unparsable new label should fail")
}

func TestAppendNoteValidation(t *testing.T) {
	f := newFx(t)
	tk := f.task("x", "inbox")
	_, err := f.svc.AppendNote(f.ctx, tk.Number, " ", "me")
	assert.ErrorContains(t, err, "must not be empty", "empty note")
	_, err = f.svc.AppendNote(f.ctx, 999, "n", "me")
	assert.ErrorIs(t, err, service.ErrNotFound, "note on missing task")
}
