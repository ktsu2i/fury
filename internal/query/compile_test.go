package query_test

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/query"
	"github.com/ktsu2i/fury/internal/store"
)

func TestCompileAgainstDB(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "fury.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO repositories (id, remote_url, owner, name, created_at) VALUES (1,'github.com/k/blog','k','blog',''),(2,'github.com/k/api','k','api','')`)
	tasks := []struct {
		id                     int
		repo                   int
		title, status, created string
		seen                   any
	}{
		{1, 1, "Refresh Tokenの検証", "inbox", "2026-12-18T01:00:00.000Z", nil},
		{2, 1, "RSSの日付", "todo", "2026-12-17T01:00:00.000Z", "2026-12-18T00:00:00.000Z"},
		{3, 2, "OG画像", "done", "2026-12-01T01:00:00.000Z", "2026-12-02T00:00:00.000Z"},
		{4, 2, "ログイン", "in_progress", "2026-12-18T02:00:00.000Z", nil},
	}
	for _, x := range tasks {
		exec(`INSERT INTO tasks (id, repository_id, title, status, priority, seen_at, created_at, updated_at) VALUES (?,?,?,?,'medium',?,?,?)`,
			x.id, x.repo, x.title, x.status, x.seen, x.created, x.created)
		exec(`INSERT INTO task_search (rowid, title, body, notes) VALUES (?,?,'','')`, x.id, x.title)
	}
	exec(`INSERT INTO task_labels VALUES (1,'type','bug'),(2,'type','bug'),(4,'area','auth')`)
	exec(`INSERT INTO runs (task_id, agent, branch, state, lease_expires_at, started_at) VALUES (4,'claude','b','running','2026-12-18T02:30:00.000Z','2026-12-18T02:00:00.000Z')`)

	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	for src, want := range map[string][]int64{
		"":                               {1, 2, 3, 4},
		"type:bug":                       {1, 2},
		"-type:bug":                      {3, 4},
		"repo:api":                       {3, 4},
		"repo:k/blog status:todo":        {2},
		"status:inbox,todo":              {1, 2},
		"is:unseen":                      {1, 4},
		"is:closed":                      {3},
		"is:stalled":                     {4},
		"created:today":                  {1, 4},
		"created:yesterday":              {2},
		"created:<2d":                    {1, 2, 4},
		"created:>2026-12-10":            {1, 2, 4},
		"created:2026-12-01":             {3},
		"created:2026-12-01..2026-12-17": {2, 3},
		"fresh":                          {1},
		"検証":                             {1}, // CJK, 2 characters: falls back to LIKE
		"\"Refresh Token\"":              {1},
		"id:TASK-3":                      {3},
		"area:auth":                      {4},
	} {
		q, err := query.Parse(src)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		c, err := q.Compile(now)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		got := run(t, db, c)
		if !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v (where %s)", src, got, want, c.Where)
		}
	}
}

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
	q, _ := query.Parse(`is:seen`)
	if c, _ := q.Compile(now); !strings.Contains(c.Where, "seen_at IS NOT NULL") {
		t.Errorf("is:seen: %s", c.Where)
	}
}
