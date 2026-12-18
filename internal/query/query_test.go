package query_test

import (
	"database/sql"
	"slices"
	"testing"

	"github.com/ktsu2i/fury/internal/query"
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

func TestQueryHelpers(t *testing.T) {
	q, _ := query.Parse(`a+b:c is:closed`)
	if q.Terms[0].Text != "a+b:c" || !q.FiltersStatus() {
		t.Errorf("terms: %+v", q.Terms)
	}
	q, _ = query.Parse(`is:seen`)
	if q.FiltersStatus() || q.Sort() != "" || !q.HasKey("is") || q.HasKey("repo") {
		t.Error("is:seen: no status filter, no sort, only the is key")
	}
}
