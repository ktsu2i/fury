package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

// PRFetcher fetches pull requests; *github.Client implements it.
type PRFetcher interface {
	FetchPRs(ctx context.Context, owner, name string, opts github.FetchOptions) ([]github.PR, string, error)
}

// SyncResult summarizes one repository's sync.
type SyncResult struct {
	Repository  string         `json:"repository"`
	PRs         int            `json:"prs"`
	Linked      []string       `json:"linked"`      // "TASK-142 ← #31"
	Transitions []StatusChange `json:"transitions"` // tasks moved by PR state
}

// StatusChange is one automatic status change.
type StatusChange struct {
	TaskID string `json:"task_id"`
	From   string `json:"from"`
	To     string `json:"to"`
	PR     int64  `json:"pr"`
}

var (
	branchTaskRe  = regexp.MustCompile(`(?i)(?:^|/)TASK-(\d+)(?:\b|-|$)`)
	trailerTaskRe = regexp.MustCompile(`(?mi)^\s*Task-ID:\s*TASK-(\d+)\s*$`)
)

// TaskRefs finds task ids a PR points at: the branch name (fury/TASK-142-…)
// and Task-ID: lines in the body or commit messages.
func TaskRefs(p github.PR) map[int64]string {
	refs := map[int64]string{}
	for _, m := range trailerTaskRe.FindAllStringSubmatch(p.Body, -1) {
		if id, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			refs[id] = "trailer"
		}
	}
	for _, msg := range p.CommitMessages {
		for _, m := range trailerTaskRe.FindAllStringSubmatch(msg, -1) {
			if id, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				refs[id] = "trailer"
			}
		}
	}
	if m := branchTaskRe.FindStringSubmatch(p.HeadRef); m != nil {
		if id, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			refs[id] = "branch"
		}
	}
	return refs
}

// syncOverlap re-fetches a little before the last sync so nothing updated
// during the previous request is missed.
const syncOverlap = 2 * time.Minute

// SyncPRs pulls PRs of a repository from GitHub, links them to tasks and
// moves the linked tasks: open PR → in_review, merged → done, closed without
// merge → back to todo. full ignores the last sync time.
func (s *Service) SyncPRs(ctx context.Context, gh PRFetcher, repoID int64, full bool) (SyncResult, error) {
	repo, err := s.q.GetRepository(ctx, repoID)
	if err != nil {
		return SyncResult{}, notFound(err, "repository %d", repoID)
	}
	res := SyncResult{Repository: repo.Owner + "/" + repo.Name, Linked: []string{}, Transitions: []StatusChange{}}
	opts := github.FetchOptions{}
	if !full && repo.PrSyncedAt.Valid {
		opts.Since = domain.ParseTime(repo.PrSyncedAt.String).Add(-syncOverlap)
	}
	started := s.now()
	prs, _, err := gh.FetchPRs(ctx, repo.Owner, repo.Name, opts)
	if err != nil {
		return res, err
	}
	// Oldest first, so the newest PR's effect on a task wins.
	for i, j := 0, len(prs)-1; i < j; i, j = i+1, j-1 {
		prs[i], prs[j] = prs[j], prs[i]
	}
	err = s.tx(ctx, func(q txn) error {
		for _, p := range prs {
			row, err := q.UpsertPullRequest(ctx, sqlc.UpsertPullRequestParams{
				RepositoryID: repo.ID, Number: p.Number, Title: p.Title, Url: p.URL, Author: p.Author,
				HeadRef: p.HeadRef, HeadSha: p.HeadSHA, Body: p.Body, State: p.State, IsDraft: boolInt(p.IsDraft),
				CiState: p.CIState, ReviewDecision: sqlNullString(p.ReviewDecision), ReviewRequested: boolInt(p.ReviewRequested),
				Mergeable: p.Mergeable, Additions: p.Additions, Deletions: p.Deletions,
				CreatedAt: domain.FormatTime(p.CreatedAt), UpdatedAt: domain.FormatTime(p.UpdatedAt), SyncedAt: started,
			})
			if err != nil {
				return fmt.Errorf("save PR #%d: %w", p.Number, err)
			}
			res.PRs++
			for id, by := range TaskRefs(p) {
				if _, err := q.GetTask(ctx, id); errors.Is(err, sql.ErrNoRows) {
					continue // a reference to a task that does not exist
				} else if err != nil {
					return err
				}
				before, err := q.ListPullRequestsForTask(ctx, id)
				if err != nil {
					return err
				}
				if err := q.LinkTaskPullRequest(ctx, sqlc.LinkTaskPullRequestParams{TaskID: id, PrID: row.ID, LinkedBy: by}); err != nil {
					return err
				}
				if !containsPR(before, row.ID) {
					res.Linked = append(res.Linked, fmt.Sprintf("%s ← #%d", domain.FormatTaskID(id), p.Number))
				}
			}
			tasks, err := q.ListTasksForPullRequest(ctx, row.ID)
			if err != nil {
				return err
			}
			for _, t := range tasks {
				ch, err := s.applyPR(ctx, q, t, row)
				if err != nil {
					return err
				}
				if ch != nil {
					res.Transitions = append(res.Transitions, *ch)
				}
			}
		}
		return q.SetRepositoryPRSyncedAt(ctx, sqlc.SetRepositoryPRSyncedAtParams{PrSyncedAt: sqlNullString(started), ID: repo.ID})
	})
	return res, err
}

// applyPR moves a linked task according to a PR's state.
func (s *Service) applyPR(ctx context.Context, q txn, t sqlc.Task, pr sqlc.PullRequest) (*StatusChange, error) {
	from := domain.Status(t.Status)
	var to domain.Status
	var by domain.Trigger
	switch pr.State {
	case "open":
		to, by = domain.StatusInReview, domain.TriggerPROpen
	case "merged":
		to, by = domain.StatusDone, domain.TriggerPRMerge
	case "closed":
		// Back to the queue only when no other PR of the task is still alive.
		others, err := q.ListPullRequestsForTask(ctx, t.ID)
		if err != nil {
			return nil, err
		}
		for _, o := range others {
			if o.ID != pr.ID && (o.State == "open" || o.State == "merged") {
				return nil, nil
			}
		}
		to, by = domain.StatusTodo, domain.TriggerPRClose
	default:
		return nil, nil
	}
	if from == to || domain.Transition(from, to, by) != nil {
		return nil, nil
	}
	if to == domain.StatusDone || to == domain.StatusTodo {
		// The work is over: end a Run still holding the task.
		state := "finished"
		if to == domain.StatusTodo {
			state = "released"
		}
		if err := s.endActiveRun(ctx, q, t.ID, state); err != nil {
			return nil, err
		}
	}
	if err := s.setStatus(ctx, q, t, to, "", "github", string(by)); err != nil {
		return nil, err
	}
	return &StatusChange{TaskID: domain.FormatTaskID(t.ID), From: from.Display(), To: to.Display(), PR: pr.Number}, nil
}

func containsPR(prs []sqlc.PullRequest, id int64) bool {
	for _, p := range prs {
		if p.ID == id {
			return true
		}
	}
	return false
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// attachPRs adds the linked PRs to each task.
func (s *Service) attachPRs(ctx context.Context, ts []*Task) error {
	if len(ts) == 0 {
		return nil
	}
	idx := map[int64]*Task{}
	ids := make([]string, 0, len(ts))
	for _, t := range ts {
		idx[t.Number] = t
		ids = append(ids, strconv.FormatInt(t.Number, 10))
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT tp.task_id, `+prColumns+` FROM task_pull_requests tp JOIN pull_requests pr ON pr.id = tp.pr_id
WHERE tp.task_id IN (SELECT value FROM json_each(?)) ORDER BY pr.number`, "["+strings.Join(ids, ",")+"]")
	type link struct {
		task int64
		pr   sqlc.PullRequest
	}
	links, err := scanAll(rows, err, func(rows *sql.Rows, l *link) error {
		return rows.Scan(append([]any{&l.task}, prScanDest(&l.pr)...)...)
	})
	for _, l := range links {
		p := l.pr
		t := idx[l.task]
		t.PullRequests = append(t.PullRequests, PRSummary{
			Number: p.Number, Title: p.Title, URL: p.Url, State: p.State, Group: string(domain.GroupOf(prFacts(p))),
		})
	}
	return err
}

const prColumns = `pr.id, pr.repository_id, pr.number, pr.title, pr.url, pr.author, pr.head_ref, pr.head_sha, pr.body,
pr.state, pr.is_draft, pr.ci_state, pr.review_decision, pr.review_requested, pr.mergeable, pr.additions, pr.deletions,
pr.created_at, pr.updated_at, pr.synced_at`

func prScanDest(p *sqlc.PullRequest) []any {
	return []any{&p.ID, &p.RepositoryID, &p.Number, &p.Title, &p.Url, &p.Author, &p.HeadRef, &p.HeadSha, &p.Body,
		&p.State, &p.IsDraft, &p.CiState, &p.ReviewDecision, &p.ReviewRequested, &p.Mergeable, &p.Additions, &p.Deletions,
		&p.CreatedAt, &p.UpdatedAt, &p.SyncedAt}
}

func prFacts(p sqlc.PullRequest) domain.PRFacts {
	return domain.PRFacts{
		State: p.State, Draft: p.IsDraft != 0, CI: p.CiState, Review: p.ReviewDecision.String,
		ReviewRequested: p.ReviewRequested != 0, Mergeable: p.Mergeable,
	}
}
