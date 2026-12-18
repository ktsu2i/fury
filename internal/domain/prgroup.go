package domain

// PRGroup is the bucket a PR is shown in. It is decided only from what
// GitHub reports about the PR.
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

// PRFacts is what grouping looks at.
type PRFacts struct {
	State           string // open / closed / merged
	Draft           bool
	CI              string // pending / success / failure / none
	Review          string // approved / changes_requested / review_required / ""
	ReviewRequested bool   // the viewer is a requested reviewer
	Mergeable       string // mergeable / conflicting / unknown
}

// GroupOf is filled in with the grouping rules.
func GroupOf(p PRFacts) PRGroup {
	switch p.State {
	case "merged":
		return GroupMerged
	case "closed":
		return GroupClosed
	}
	return GroupWaitingForCI
}
