package service_test

import (
	"testing"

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
}
