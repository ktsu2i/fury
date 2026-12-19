package domain_test

import (
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTaskID(t *testing.T) {
	for in, want := range map[string]int64{"TASK-142": 142, "task-7": 7, "3": 3} {
		got, err := domain.ParseTaskID(in)
		require.NoError(t, err, "%s: got %d,", in, got)
		assert.Equal(t, want, got, "%s: got %d, %v", in, got, err)
	}
	for _, in := range []string{"", "TASK-", "TASK-x", "-1", "0"} {
		_, err := domain.ParseTaskID(in)
		assert.Error(t, err, "%q: expected error", in)
	}
}

func TestParseStatus(t *testing.T) {
	s, err := domain.ParseStatus("in-progress")
	require.NoError(t, err, "got %v", s)
	require.Equal(t, domain.StatusInProgress, s, "got %v %v", s, err)
	assert.Equal(t, "in-progress", s.Display(), "got %v %v", s, err)
	_, err = domain.ParseStatus("wip")
	assert.Error(t, err, "expected error")
}

func TestTimeRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 18, 1, 2, 3, 4e6, time.FixedZone("JST", 9*3600))
	got := domain.ParseTime(domain.FormatTime(now))
	assert.True(t, got.Equal(now), "got %v want %v", got, now)
}

func TestFormatTimeKeepsZone(t *testing.T) {
	now := time.Date(2026, 12, 20, 4, 58, 7, 71291000, time.FixedZone("JST", 9*3600))
	assert.Equal(t, "2026-12-20T04:58:07.071291+09:00", domain.FormatTime(now))
}

func TestParseTimeUTC(t *testing.T) {
	got := domain.ParseTime("2026-12-18T00:00:00.000Z")
	assert.True(t, got.Equal(time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)), "got %v", got)
}

func TestEmptyTime(t *testing.T) { assert.True(t, domain.ParseTime("").IsZero()) }
