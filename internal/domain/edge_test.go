package domain

import "testing"

func TestParseTimeRFC3339(t *testing.T) {
	if got := ParseTime("2026-12-18T09:00:00+09:00"); FormatTime(got) != "2026-12-18T00:00:00.000Z" {
		t.Errorf("got %v", got)
	}
}

func TestUnknownGroupLabel(t *testing.T) {
	if got := PRGroup("custom").Label(); got != "custom" {
		t.Errorf("got %q", got)
	}
}
