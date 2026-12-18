package service_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/service"
)

func TestTasksDatabaseFailures(t *testing.T) {
	exhaust(t, "GetTask", func(t testing.TB) (*fx, func() error) {
		f, tk := rich(t)
		return f, func() error { _, err := f.svc.GetTask(f.ctx, tk.Number); return err }
	})

	exhaust(t, "CreateTask", func(t testing.TB) (*fx, func() error) {
		f := newFx(t)
		return f, func() error {
			_, err := f.svc.CreateTask(f.ctx, f.repo, f.cfg, service.CreateTaskInput{Title: "x", Labels: []string{"type:bug"}}, "me")
			return err
		}
	})
}

func TestCreateTaskValidation(t *testing.T) {
	f := newFx(t)
	_, err := f.svc.CreateTask(f.ctx, f.repo, f.cfg, service.CreateTaskInput{Title: " "}, "me")
	assert.ErrorContains(t, err, "title is required", "empty title")
	_, err = f.svc.CreateTask(f.ctx, f.repo, f.cfg, service.CreateTaskInput{Title: "x", Status: "bogus"}, "me")
	assert.ErrorContains(t, err, "unknown status", "bad status")
	_, err = f.svc.CreateTask(f.ctx, f.repo, f.cfg, service.CreateTaskInput{Title: "x", Labels: []string{"nocolon", "type:nope", "area:ui", "area:api"}}, "me")
	assert.ErrorContains(t, err, "invalid label", "bad labels")
	assert.ErrorContains(t, err, "allows only one value", "single group")

	f.cfg.Template = "## Template"
	tk, err := f.svc.CreateTask(f.ctx, f.repo, f.cfg, service.CreateTaskInput{Title: "x"}, "me")
	require.NoError(t, err, "template body: %q", tk.Body)
	assert.Equal(t, "## Template", tk.Body, "template body: %q %v", tk.Body, err)
}
