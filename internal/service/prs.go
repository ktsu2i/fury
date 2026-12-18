package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

// PullRequest is a cached PR with its group and linked tasks.
type PullRequest struct {
	ID              int64    `json:"id"`
	Repository      string   `json:"repository"`
	Number          int64    `json:"number"`
	Title           string   `json:"title"`
	URL             string   `json:"url"`
	Author          string   `json:"author"`
	HeadRef         string   `json:"head_ref"`
	State           string   `json:"state"`
	Draft           bool     `json:"draft"`
	CIState         string   `json:"ci_state"`
	ReviewDecision  string   `json:"review_decision,omitempty"`
	ReviewRequested bool     `json:"review_requested"`
	Mergeable       string   `json:"mergeable"`
	Additions       int64    `json:"additions"`
	Deletions       int64    `json:"deletions"`
	Group           string   `json:"group"`
	GroupLabel      string   `json:"group_label"`
	Tasks           []string `json:"tasks"` // TASK-142
	CreatedAt       string   `json:"created_at"`
	UpdatedAt       string   `json:"updated_at"`
	SyncedAt        string   `json:"synced_at"`
}

func toPR(p sqlc.PullRequest, repo string) PullRequest {
	g := domain.GroupOf(prFacts(p))
	return PullRequest{
		ID: p.ID, Repository: repo, Number: p.Number, Title: p.Title, URL: p.Url, Author: p.Author, HeadRef: p.HeadRef,
		State: p.State, Draft: p.IsDraft != 0, CIState: p.CiState, ReviewDecision: p.ReviewDecision.String,
		ReviewRequested: p.ReviewRequested != 0, Mergeable: p.Mergeable, Additions: p.Additions, Deletions: p.Deletions,
		Group: string(g), GroupLabel: g.Label(), Tasks: []string{},
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt, SyncedAt: p.SyncedAt,
	}
}

// PRListOptions selects PRs.
type PRListOptions struct {
	RepositoryID int64
	Groups       []domain.PRGroup // empty = all open groups
	Limit        int
}

// ListPRs returns PRs ordered by group, then most recently updated.
// Merged and closed PRs are returned only when their group is asked for.
func (s *Service) ListPRs(ctx context.Context, opts PRListOptions) ([]PullRequest, error) {
	want := map[domain.PRGroup]bool{}
	groups := opts.Groups
	if len(groups) == 0 {
		groups = domain.OpenGroups
	}
	states := []string{}
	for _, g := range groups {
		want[g] = true
		switch g {
		case domain.GroupMerged:
			states = append(states, "'merged'")
		case domain.GroupClosed:
			states = append(states, "'closed'")
		default:
			states = append(states, "'open'")
		}
	}
	q := `SELECT ` + prColumns + `, r.owner || '/' || r.name FROM pull_requests pr JOIN repositories r ON r.id = pr.repository_id
WHERE pr.state IN (` + strings.Join(states, ",") + `)`
	var args []any
	if opts.RepositoryID != 0 {
		q += ` AND pr.repository_id = ?`
		args = append(args, opts.RepositoryID)
	}
	q += ` ORDER BY pr.updated_at DESC`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byGroup := map[domain.PRGroup][]PullRequest{}
	for rows.Next() {
		var p sqlc.PullRequest
		var repo string
		if err := rows.Scan(append(prScanDest(&p), &repo)...); err != nil {
			return nil, err
		}
		pr := toPR(p, repo)
		if want[domain.PRGroup(pr.Group)] {
			byGroup[domain.PRGroup(pr.Group)] = append(byGroup[domain.PRGroup(pr.Group)], pr)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := []PullRequest{}
	for _, g := range append(append([]domain.PRGroup{}, domain.OpenGroups...), domain.GroupMerged, domain.GroupClosed) {
		out = append(out, byGroup[g]...)
	}
	if opts.Limit > 0 && len(out) > opts.Limit {
		out = out[:opts.Limit]
	}
	return out, s.attachPRTasks(ctx, out)
}

func (s *Service) attachPRTasks(ctx context.Context, prs []PullRequest) error {
	if len(prs) == 0 {
		return nil
	}
	idx := map[int64]int{}
	ids := make([]string, len(prs))
	for i, p := range prs {
		idx[p.ID] = i
		ids[i] = fmt.Sprint(p.ID)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT pr_id, task_id FROM task_pull_requests WHERE pr_id IN (SELECT value FROM json_each(?)) ORDER BY task_id`,
		"["+strings.Join(ids, ",")+"]")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var prID, taskID int64
		if err := rows.Scan(&prID, &taskID); err != nil {
			return err
		}
		i := idx[prID]
		prs[i].Tasks = append(prs[i].Tasks, domain.FormatTaskID(taskID))
	}
	return rows.Err()
}

// GetPR returns one cached PR by repository and number.
func (s *Service) GetPR(ctx context.Context, repoID, number int64) (PullRequest, error) {
	p, err := s.q.GetPullRequestByNumber(ctx, sqlc.GetPullRequestByNumberParams{RepositoryID: repoID, Number: number})
	if err != nil {
		return PullRequest{}, notFound(err, "PR #%d (run fury pr sync first)", number)
	}
	repo, err := s.q.GetRepository(ctx, repoID)
	if err != nil {
		return PullRequest{}, err
	}
	out := []PullRequest{toPR(p, repo.Owner+"/"+repo.Name)}
	if err := s.attachPRTasks(ctx, out); err != nil {
		return PullRequest{}, err
	}
	return out[0], nil
}

// LinkPR links (or unlinks) a PR to a task by hand and applies its state.
func (s *Service) LinkPR(ctx context.Context, repoID, number, taskID int64, unlink bool) (PullRequest, *StatusChange, error) {
	var change *StatusChange
	err := s.tx(ctx, func(q txn) error {
		p, err := q.GetPullRequestByNumber(ctx, sqlc.GetPullRequestByNumberParams{RepositoryID: repoID, Number: number})
		if err != nil {
			return notFound(err, "PR #%d (run fury pr sync first)", number)
		}
		t, err := q.GetTask(ctx, taskID)
		if err != nil {
			return notFound(err, "%s", domain.FormatTaskID(taskID))
		}
		if unlink {
			return q.UnlinkTaskPullRequest(ctx, sqlc.UnlinkTaskPullRequestParams{TaskID: taskID, PrID: p.ID})
		}
		if err := q.LinkTaskPullRequest(ctx, sqlc.LinkTaskPullRequestParams{TaskID: taskID, PrID: p.ID, LinkedBy: "manual"}); err != nil {
			return err
		}
		change, err = s.applyPR(ctx, q, t, p)
		return err
	})
	if err != nil {
		return PullRequest{}, nil, err
	}
	pr, err := s.GetPR(ctx, repoID, number)
	return pr, change, err
}

// ParsePRGroup accepts ready, needs-review, needs-fixes, waiting, draft, merged, closed.
func ParsePRGroup(s string) (domain.PRGroup, error) {
	switch strings.ReplaceAll(strings.ToLower(s), "-", "_") {
	case "ready", "ready_to_merge":
		return domain.GroupReadyToMerge, nil
	case "needs_review", "needs_my_review", "review":
		return domain.GroupNeedsMyReview, nil
	case "needs_fixes", "fixes":
		return domain.GroupNeedsFixes, nil
	case "waiting", "waiting_for_ci", "ci":
		return domain.GroupWaitingForCI, nil
	case "draft":
		return domain.GroupDraft, nil
	case "merged":
		return domain.GroupMerged, nil
	case "closed":
		return domain.GroupClosed, nil
	}
	return "", fmt.Errorf("unknown PR group %q", s)
}
