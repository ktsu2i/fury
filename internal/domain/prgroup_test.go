package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGroupOf(t *testing.T) {
	cases := []struct {
		name string
		in   PRFacts
		want PRGroup
	}{
		{"merged", PRFacts{State: "merged", CI: "failure"}, GroupMerged},
		{"closed", PRFacts{State: "closed"}, GroupClosed},
		{"draft wins over failure", PRFacts{State: "open", Draft: true, CI: "failure"}, GroupDraft},
		{"ci failure", PRFacts{State: "open", CI: "failure", Review: "approved"}, GroupNeedsFixes},
		{"changes requested", PRFacts{State: "open", CI: "success", Review: "changes_requested"}, GroupNeedsFixes},
		{"conflict", PRFacts{State: "open", CI: "success", Review: "approved", Mergeable: "conflicting"}, GroupNeedsFixes},
		{"pending", PRFacts{State: "open", CI: "pending"}, GroupWaitingForCI},
		{"approved green", PRFacts{State: "open", CI: "success", Review: "approved", Mergeable: "mergeable"}, GroupReadyToMerge},
		{"approved no ci", PRFacts{State: "open", CI: "none", Review: "approved"}, GroupReadyToMerge},
		{"green unreviewed", PRFacts{State: "open", CI: "success", Review: "review_required"}, GroupNeedsMyReview},
		{"no ci no review", PRFacts{State: "open", CI: "none"}, GroupNeedsMyReview},
	}
	for _, c := range cases {
		got := GroupOf(c.in)
		assert.Equal(t, c.want, got, "%s: got %s", c.name, got)
	}
}

func TestUnknownGroupLabel(t *testing.T) {
	got := PRGroup("custom").Label()
	assert.Equal(t, "custom", got)
}
