package domain

import (
	"testing"
	"time"
)

func TestParseTaskID(t *testing.T) {
	for in, want := range map[string]int64{"TASK-142": 142, "task-7": 7, "3": 3} {
		got, err := ParseTaskID(in)
		if err != nil || got != want {
			t.Errorf("%s: got %d, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "TASK-", "TASK-x", "-1", "0"} {
		if _, err := ParseTaskID(in); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}

func TestParseStatus(t *testing.T) {
	s, err := ParseStatus("in-progress")
	if err != nil || s != StatusInProgress || s.Display() != "in-progress" {
		t.Errorf("got %v %v", s, err)
	}
	if _, err := ParseStatus("wip"); err == nil {
		t.Error("expected error")
	}
}

func TestTimeRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 18, 1, 2, 3, 4e6, time.FixedZone("JST", 9*3600))
	if got := ParseTime(FormatTime(now)); !got.Equal(now) {
		t.Errorf("got %v want %v", got, now)
	}
}

func TestParseTimeRFC3339(t *testing.T) {
	if got := ParseTime("2026-12-18T09:00:00+09:00"); FormatTime(got) != "2026-12-18T00:00:00.000Z" {
		t.Errorf("got %v", got)
	}
}
