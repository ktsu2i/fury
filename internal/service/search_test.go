package service_test

import (
	"testing"

	"github.com/ktsu2i/fury/internal/service"
)

func TestSearchDatabaseFailures(t *testing.T) {
	exhaust(t, "SearchTasks", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		return f, func() error {
			_, err := f.svc.SearchTasks(f.ctx, service.SearchOptions{Words: []string{"rich"}})
			return err
		}
	})
}
