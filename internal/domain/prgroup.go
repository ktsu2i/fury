package domain

// PRGroup is the bucket a PR is shown in. It is decided only from what
// GitHub reports about the PR; whether an Agent is fixing it is not known.
type PRGroup string

const (
	GroupReadyToMerge  PRGroup = "ready_to_merge"
	GroupNeedsMyReview PRGroup = "needs_my_review"
	GroupNeedsFixes    PRGroup = "needs_fixes"
	GroupWaitingForCI  PRGroup = "waiting_for_ci"
	GroupDraft         PRGroup = "draft"
	GroupMerged        PRGroup = "merged"
	GroupClosed        PRGroup = "closed"
)

// OpenGroups are the groups of open PRs in display order.
var OpenGroups = []PRGroup{GroupReadyToMerge, GroupNeedsMyReview, GroupNeedsFixes, GroupWaitingForCI, GroupDraft}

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
	case GroupDraft:
		return "Draft"
	case GroupMerged:
		return "Merged"
	case GroupClosed:
		return "Closed"
	}
	return string(g)
}

// PRFacts is what grouping looks at.
type PRFacts struct {
	State           string // open / closed / merged
	Draft           bool
	CI              string // pending / success / failure / none
	Review          string // approved / changes_requested / review_required / ""
	ReviewRequested bool   // the viewer is a requested reviewer
	Mergeable       string // mergeable / conflicting / unknown
}

// GroupOf buckets a PR. Rules, first match wins:
//
//	merged / closed           → Merged / Closed
//	draft                     → Draft
//	CI failed, changes requested or conflicting → Needs fixes
//	CI running                → Waiting for CI
//	approved                  → Ready to merge
//	otherwise (green, not yet approved) → Needs my review
func GroupOf(p PRFacts) PRGroup {
	switch {
	case p.State == "merged":
		return GroupMerged
	case p.State == "closed":
		return GroupClosed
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
