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
		{"queued wins over pending", domain.PRFacts{Queued: true, CI: "pending", Review: "approved"}, domain.GroupQueued},
		{"draft wins over failure", domain.PRFacts{Draft: true, CI: "failure"}, domain.GroupDraft},
		{"ci failure", domain.PRFacts{CI: "failure", Review: "approved"}, domain.GroupNeedsFixes},
		{"changes requested", domain.PRFacts{CI: "success", Review: "changes_requested"}, domain.GroupNeedsFixes},
		{"conflict", domain.PRFacts{CI: "success", Review: "approved", Mergeable: "conflicting"}, domain.GroupNeedsFixes},
		{"pending", domain.PRFacts{CI: "pending"}, domain.GroupWaitingForCI},
		{"approved green", domain.PRFacts{CI: "success", Review: "approved", Mergeable: "mergeable"}, domain.GroupReadyToMerge},
		{"approved no ci", domain.PRFacts{CI: "none", Review: "approved"}, domain.GroupReadyToMerge},
		{"green unreviewed", domain.PRFacts{CI: "success", Review: "review_required"}, domain.GroupNeedsMyReview},
		{"no ci no review", domain.PRFacts{CI: "none"}, domain.GroupNeedsMyReview},
	}
	for _, c := range cases {
		got := domain.GroupOf(c.in)
		assert.Contains(t, domain.Groups, got)
		assert.NotEqual(t, string(got), got.Label())
		assert.Equal(t, c.want, got, "%s: got %s", c.name, got)
	}
}

func TestUnknownGroupLabel(t *testing.T) {
	got := domain.PRGroup("custom").Label()
	assert.Equal(t, "custom", got)
}
