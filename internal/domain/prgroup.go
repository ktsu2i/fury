package domain

// PRGroup is decided only from what GitHub reports about the PR, so whether
// an Agent is fixing it is not known.
type PRGroup string

const (
	GroupDraft          PRGroup = "draft"
	GroupWaitingForCI   PRGroup = "waiting_for_ci"
	GroupAwaitingReview PRGroup = "awaiting_review"
	GroupChangesNeeded  PRGroup = "changes_needed"
	GroupReadyToMerge   PRGroup = "ready_to_merge"
	GroupInMergeQueue   PRGroup = "in_merge_queue"
)

var Groups = []PRGroup{GroupDraft, GroupWaitingForCI, GroupAwaitingReview, GroupChangesNeeded, GroupReadyToMerge, GroupInMergeQueue}

func (g PRGroup) Label() string {
	switch g {
	case GroupDraft:
		return "Draft"
	case GroupWaitingForCI:
		return "Waiting for CI"
	case GroupAwaitingReview:
		return "Awaiting Review"
	case GroupChangesNeeded:
		return "Changes Needed"
	case GroupReadyToMerge:
		return "Ready to Merge"
	case GroupInMergeQueue:
		return "In Merge Queue"
	}
	return string(g)
}

type PRFacts struct {
	Queued    bool // in the merge queue
	Draft     bool
	CI        string // pending / success / failure / none
	Review    string // approved / changes_requested / review_required / ""
	Mergeable string // mergeable / conflicting / unknown
}

func GroupOf(p PRFacts) PRGroup {
	switch {
	case p.Queued:
		return GroupInMergeQueue
	case p.Draft:
		return GroupDraft
	case p.CI == "failure" || p.Review == "changes_requested" || p.Mergeable == "conflicting":
		return GroupChangesNeeded
	case p.CI == "pending":
		return GroupWaitingForCI
	case p.Review == "approved":
		return GroupReadyToMerge
	default:
		return GroupAwaitingReview
	}
}
