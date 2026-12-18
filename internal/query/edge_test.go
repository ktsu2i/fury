package query_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/query"
)

func TestCompileEdges(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	for _, s := range []string{
		`sort:created priority:HIGH`,
		`is:seen,updated,open`,
		`created:>3d updated:>2026-12-01 updated:>=today updated:<yesterday updated:<=2026-12-01`,
		`created:7d created:yesterday..today`,
		`a+b:c`, // not a key: free text
		`is:closed`,
	} {
		q, err := query.Parse(s)
		if err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		if _, err := q.Compile(now); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
	for _, s := range []string{
		`status:bogus`, `id:x`, `created:x..today`, `created:today..x`, `created:>x`, `created:x`, `sort:created,updated`,
		`key:"unclosed`,
	} {
		q, err := query.Parse(s)
		if err != nil {
			continue
		}
		if _, err := q.Compile(now); err == nil {
			t.Errorf("%q: expected a compile error", s)
		}
	}
	q, _ := query.Parse(`a+b:c is:closed`)
	if q.Terms[0].Text != "a+b:c" || !q.FiltersStatus() {
		t.Errorf("terms: %+v", q.Terms)
	}
	q, _ = query.Parse(`is:seen`)
	if q.FiltersStatus() || q.Sort() != "" || !q.HasKey("is") || q.HasKey("repo") {
		t.Error("is:seen: no status filter, no sort, only the is key")
	}
	if c, _ := q.Compile(now); !strings.Contains(c.Where, "seen_at IS NOT NULL") {
		t.Errorf("is:seen: %s", c.Where)
	}
}
