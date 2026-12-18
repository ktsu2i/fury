package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTaskID(t *testing.T) {
	for in, want := range map[string]int64{"TASK-142": 142, "task-7": 7, "3": 3} {
		got, err := ParseTaskID(in)
		require.NoError(t, err, "%s: got %d,", in, got)
		assert.Equal(t, want, got, "%s: got %d, %v", in, got, err)
	}
	for _, in := range []string{"", "TASK-", "TASK-x", "-1", "0"} {
		_, err := ParseTaskID(in)
		assert.Error(t, err, "%q: expected error", in)
	}
}

func TestParseStatus(t *testing.T) {
	s, err := ParseStatus("in-progress")
	require.NoError(t, err, "got %v", s)
	require.Equal(t, StatusInProgress, s, "got %v %v", s, err)
	assert.Equal(t, "in-progress", s.Display(), "got %v %v", s, err)
	_, err = ParseStatus("wip")
	assert.Error(t, err, "expected error")
}

func TestTimeRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 18, 1, 2, 3, 4e6, time.FixedZone("JST", 9*3600))
	got := ParseTime(FormatTime(now))
	assert.True(t, got.Equal(now), "got %v want %v", got, now)
}

func TestParseTimeRFC3339(t *testing.T) {
	got := ParseTime("2026-12-18T09:00:00+09:00")
	assert.Equal(t, "2026-12-18T00:00:00.000Z", FormatTime(got), "got %v", got)
}
