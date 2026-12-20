package query_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/query"
)

func TestPredicates(t *testing.T) {
	now := time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC)
	task := domain.Task{ID: "TASK-3", Title: "Refresh Token", Body: "認証", Notes: "file.go", Labels: []string{"type:bug"}, Repository: "example/code", Status: "in_progress", Priority: "high", CreatedAt: "2026-12-18T00:00:00Z", UpdatedAt: domain.FormatTime(now)}
	for _, tc := range []struct {
		q              string
		anyWord, match bool
	}{
		{"", false, true},
		{"status:in-progress priority:high repo:code type:bug sort:priority", false, true},
		{"status:todo,in-progress -type:bug", false, false},
		{"id:3 repo:example/code is:open", false, true},
		{"created:yesterday updated:today", false, true},
		{"created:2026-12-17..2026-12-18 updated:<3d", false, true},
		{"created:>2026-12-18", false, false},
		{"created:>=2026-12-18 created:<today created:<=yesterday", false, true},
		{"updated:>3d", false, false},
		{"refresh 認証 file.go", false, true},
		{"\"refresh token\" -missing", false, true},
		{"missing 認証", false, false},
		{"missing 認証", true, true},
		{"missing 認証 -refresh", true, false},
		{"missing 認証 status:todo", true, false},
		{"is:closed", false, false},
		{"-is:open", false, false},
		{"-status:todo", false, true},
		{"-id:4", false, true},
		{"TASK-3", false, true},
		{"task-3 3", false, true},
		{"TASK-33", false, false},
		{"missing 3", true, true},
		{"-3", false, false},
	} {
		q, err := query.Parse(tc.q)
		require.NoError(t, err)
		p, err := q.Compile(now, tc.anyWord)
		require.NoError(t, err)
		assert.Equal(t, tc.match, p(task), tc.q)
	}
	done := domain.Task{ID: "TASK-1", Status: "done"}
	for q, match := range map[string]bool{"-status:inbox": false, "-id:3": false, "-is:open": true, "status:done": true} {
		parsed, err := query.Parse(q)
		require.NoError(t, err)
		p, err := parsed.Compile(now, false)
		require.NoError(t, err)
		assert.Equal(t, match, p(done), q)
	}
	for _, bad := range []string{"status:unknown", "id:x", "created:bad", "updated:bad..today", "created:=>today"} {
		q, err := query.Parse(bad)
		require.NoError(t, err)
		_, err = q.Compile(now, false)
		assert.Error(t, err, bad)
	}
}
