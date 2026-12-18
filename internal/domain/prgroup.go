package domain

// PRGroup is the bucket an open PR is shown in. It is decided only from what
// GitHub reports about the PR; whether an Agent is fixing it is not known.
type PRGroup string

const (
	GroupReadyToMerge  PRGroup = "ready_to_merge"
	GroupNeedsMyReview PRGroup = "needs_my_review"
	GroupNeedsFixes    PRGroup = "needs_fixes"
	GroupWaitingForCI  PRGroup = "waiting_for_ci"
	GroupQueued        PRGroup = "queued_to_merge"
	GroupDraft         PRGroup = "draft"
)

// Groups are the groups in display order.
var Groups = []PRGroup{GroupReadyToMerge, GroupNeedsMyReview, GroupNeedsFixes, GroupWaitingForCI, GroupQueued, GroupDraft}

// Label is the heading shown for the group.
func (g PRGroup) Label() string {
	switch g {
	case GroupReadyToMerge:
		return "Ready to merge"
	case GroupNeedsMyReview:
		return "Needs my review"
	case GroupNeedsFixes:
		return "Needs fixes"
	case GroupWaitingForCI:
		return "Waiting for CI"
	case GroupQueued:
		return "Queued to merge"
	case GroupDraft:
		return "Draft"
	}
	return string(g)
}

// PRFacts is what grouping looks at. Only open PRs are grouped.
type PRFacts struct {
	Queued    bool // in the merge queue
	Draft     bool
	CI        string // pending / success / failure / none
	Review    string // approved / changes_requested / review_required / ""
	Mergeable string // mergeable / conflicting / unknown
}

// GroupOf buckets an open PR. Rules, first match wins:
//
//	in the merge queue        → Queued to merge
//	draft                     → Draft
//	CI failed, changes requested or conflicting → Needs fixes
//	CI running                → Waiting for CI
//	approved                  → Ready to merge
//	otherwise (green, not yet approved) → Needs my review
func GroupOf(p PRFacts) PRGroup {
	switch {
	case p.Queued:
		return GroupQueued
	case p.Draft:
		return GroupDraft
	case p.CI == "failure" || p.Review == "changes_requested" || p.Mergeable == "conflicting":
		return GroupNeedsFixes
	case p.CI == "pending":
		return GroupWaitingForCI
	case p.Review == "approved":
		return GroupReadyToMerge
	default:
		return GroupNeedsMyReview
	}
}
