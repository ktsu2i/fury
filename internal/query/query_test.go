package query_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/query"
	"github.com/ktsu2i/fury/internal/store"
)

func TestParse(t *testing.T) {
	q, err := query.Parse(`status:todo,in-progress -type:bug "refresh token" repo:ktsu2i/blog area:"auth flow" sort:priority`)
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Terms) != 6 {
		t.Fatalf("terms: %+v", q.Terms)
	}
	if q.Terms[0].Key != "status" || !slices.Equal(q.Terms[0].Values, []string{"todo", "in-progress"}) {
		t.Errorf("status term: %+v", q.Terms[0])
	}
	if !q.Terms[1].Neg || q.Terms[1].Key != "type" {
		t.Errorf("negated label: %+v", q.Terms[1])
	}
	if q.Terms[2].Text != "refresh token" {
		t.Errorf("phrase: %+v", q.Terms[2])
	}
	if q.Terms[4].Values[0] != "auth flow" {
		t.Errorf("quoted value: %+v", q.Terms[4])
	}
	if q.Sort() != "priority" || !q.FiltersStatus() {
		t.Error("sort / status detection")
	}
	for _, bad := range []string{`"unclosed`, `is:nope`, `status:`, `sort:x`} {
		if _, err := query.Parse(bad); err == nil {
			t.Errorf("%q: expected error", bad)
		}
	}
	// A URL-ish word with a colon but an odd key stays free text.
	q, _ = query.Parse(`src/auth/refresh.ts`)
	if q.Terms[0].Text != "src/auth/refresh.ts" {
		t.Errorf("path as text: %+v", q.Terms[0])
	}
}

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

func run(t *testing.T, db *sql.DB, c query.SQL) []int64 {
	t.Helper()
	q := "SELECT t.id FROM tasks t"
	if c.Where != "" {
		q += " WHERE " + c.Where
	}
	rows, err := db.Query(q+" ORDER BY t.id", c.Args...)
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}
