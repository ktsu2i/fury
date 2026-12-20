package query_test

import (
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
	for _, bad := range []string{`"unclosed`, `is:nope`, `-sort:priority`, `type:"bad`, `status:`, `sort:x`} {
		_, err := query.Parse(bad)
		assert.Error(t, err, "%q: expected error", bad)
	}
	q, _ = query.Parse(`src/auth/refresh.ts`)
	assert.Equal(t, "src/auth/refresh.ts", q.Terms[0].Text, "path as text: %+v", q.Terms[0])
}

func TestQueryHelpers(t *testing.T) {
	q, _ := query.Parse(`a+b:c is:closed`)
	require.Equal(t, "a+b:c", q.Terms[0].Text, "terms: %+v", q.Terms)
	assert.True(t, q.FiltersStatus(), "terms: %+v", q.Terms)
	for _, s := range []string{`-status:inbox`, `-id:3`, `type:bug -status:todo,done`} {
		q, _ = query.Parse(s)
		assert.False(t, q.FiltersStatus(), s)
	}
	for _, s := range []string{`-is:open`, `-status:inbox status:done`, `-id:3 id:4`} {
		q, _ = query.Parse(s)
		assert.True(t, q.FiltersStatus(), s)
	}
	q, _ = query.Parse(`type:bug`)
	require.False(t, q.FiltersStatus(), "type:bug: no status filter, no sort, only the type key")
	require.Empty(t, q.Sort(), "type:bug: no status filter, no sort, only the type key")
	require.True(t, q.HasKey("type"), "type:bug: no status filter, no sort, only the type key")
	assert.False(t, q.HasKey("repo"), "type:bug: no status filter, no sort, only the type key")
}

func TestIsFieldKey(t *testing.T) {
	assert.True(t, query.IsFieldKey("status"))
	assert.False(t, query.IsFieldKey("type"))
}
