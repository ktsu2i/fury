package domain_test

import (
	"testing"

	"github.com/ktsu2i/fury/internal/domain"

	"github.com/stretchr/testify/assert"
)

func TestGroupOf(t *testing.T) {
	cases := []struct {
		name string
		in   domain.PRFacts
		want domain.PRGroup
	}{
		{"merged", domain.PRFacts{State: "merged", CI: "failure"}, domain.GroupMerged},
		{"closed", domain.PRFacts{State: "closed"}, domain.GroupClosed},
		{"draft wins over failure", domain.PRFacts{State: "open", Draft: true, CI: "failure"}, domain.GroupDraft},
		{"ci failure", domain.PRFacts{State: "open", CI: "failure", Review: "approved"}, domain.GroupNeedsFixes},
		{"changes requested", domain.PRFacts{State: "open", CI: "success", Review: "changes_requested"}, domain.GroupNeedsFixes},
		{"conflict", domain.PRFacts{State: "open", CI: "success", Review: "approved", Mergeable: "conflicting"}, domain.GroupNeedsFixes},
		{"pending", domain.PRFacts{State: "open", CI: "pending"}, domain.GroupWaitingForCI},
		{"approved green", domain.PRFacts{State: "open", CI: "success", Review: "approved", Mergeable: "mergeable"}, domain.GroupReadyToMerge},
		{"approved no ci", domain.PRFacts{State: "open", CI: "none", Review: "approved"}, domain.GroupReadyToMerge},
		{"green unreviewed", domain.PRFacts{State: "open", CI: "success", Review: "review_required"}, domain.GroupNeedsMyReview},
		{"no ci no review", domain.PRFacts{State: "open", CI: "none"}, domain.GroupNeedsMyReview},
	}
	for _, c := range cases {
		got := domain.GroupOf(c.in)
		assert.NotEmpty(t, got.Label())
		assert.Equal(t, c.want, got, "%s: got %s", c.name, got)
	}
}

func TestUnknownGroupLabel(t *testing.T) {
	got := domain.PRGroup("custom").Label()
	assert.Equal(t, "custom", got)
}
