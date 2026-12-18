package domain

import "testing"

func TestSetChecklistItem(t *testing.T) {
	body := "## AC\n- [ ] one\n```\n- [ ] code\n```\n* [x] two\n"
	got, err := SetChecklistItem(body, 1, false)
	if err != nil || got != "## AC\n- [ ] one\n```\n- [ ] code\n```\n* [ ] two\n" {
		t.Errorf("uncheck: %q %v", got, err)
	}
	got, err = SetChecklistItem(body, 0, true)
	if err != nil || got != "## AC\n- [x] one\n```\n- [ ] code\n```\n* [x] two\n" {
		t.Errorf("check: %q %v", got, err)
	}
	if _, err := SetChecklistItem(body, 2, true); err == nil {
		t.Error("out of range should fail")
	}
}
