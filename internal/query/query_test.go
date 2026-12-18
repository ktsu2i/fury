package query_test

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/query"
)

func TestParse(t *testing.T) {
	q, err := query.Parse(`status:todo,in-progress -type:bug "refresh token" repo:ktsu2i/blog area:"auth flow" sort:priority`)
	require.NoError(t, err)
	require.Len(t, q.Terms, 6, "terms")
	require.Equal(t, "status", q.Terms[0].Key, "status term: %+v", q.Terms[0])
	assert.Equal(t, []string{"todo", "in-progress"}, q.Terms[0].Values, "status term: %+v", q.Terms[0])
	require.True(t, q.Terms[1].Neg, "negated label: %+v", q.Terms[1])
	assert.Equal(t, "type", q.Terms[1].Key, "negated label: %+v", q.Terms[1])
	assert.Equal(t, "refresh token", q.Terms[2].Text, "phrase: %+v", q.Terms[2])
	assert.Equal(t, "auth flow", q.Terms[4].Values[0], "quoted value: %+v", q.Terms[4])
	require.Equal(t, "priority", q.Sort(), "sort / status detection")
	assert.True(t, q.FiltersStatus(), "sort / status detection")
	for _, bad := range []string{`"unclosed`, `is:nope`, `status:`, `sort:x`} {
		_, err := query.Parse(bad)
		assert.Error(t, err, "%q: expected error", bad)
	}
	// A URL-ish word with a colon but an odd key stays free text.
	q, _ = query.Parse(`src/auth/refresh.ts`)
	assert.Equal(t, "src/auth/refresh.ts", q.Terms[0].Text, "path as text: %+v", q.Terms[0])
}

func run(t *testing.T, db *sql.DB, c query.SQL) []int64 {
	t.Helper()
	q := "SELECT t.id FROM tasks t"
	if c.Where != "" {
		q += " WHERE " + c.Where
	}
	rows, err := db.QueryContext(t.Context(), q+" ORDER BY t.id", c.Args...)
	require.NoError(t, err, "%s", q)
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		require.NoError(t, rows.Scan(&id))
		out = append(out, id)
	}
	require.NoError(t, rows.Err())
	return out
}

func TestQueryHelpers(t *testing.T) {
	q, _ := query.Parse(`a+b:c is:closed`)
	require.Equal(t, "a+b:c", q.Terms[0].Text, "terms: %+v", q.Terms)
	assert.True(t, q.FiltersStatus(), "terms: %+v", q.Terms)
	q, _ = query.Parse(`is:seen`)
	require.False(t, q.FiltersStatus(), "is:seen: no status filter, no sort, only the is key")
	require.Empty(t, q.Sort(), "is:seen: no status filter, no sort, only the is key")
	require.True(t, q.HasKey("is"), "is:seen: no status filter, no sort, only the is key")
	assert.False(t, q.HasKey("repo"), "is:seen: no status filter, no sort, only the is key")
}
