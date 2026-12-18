package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

// DefaultLease is how long a claim holds a task before it counts as stalled
// unless the Agent extends it (fury run update --extend).
const DefaultLease = time.Hour

// ErrNothingToClaim means there is no todo task to claim.
var ErrNothingToClaim = errors.New("no todo task to claim")

// ClaimOptions selects what to claim.
type ClaimOptions struct {
	TaskID       int64 // a specific task; 0 = the next one
	RepositoryID int64 // 0 = any repository
	Agent        string
	SessionURL   string
	Lease        time.Duration
}

// Claimed is the result of a claim.
type Claimed struct {
	Task Task `json:"task"`
	Run  Run  `json:"run"`
}

func (s *Service) toRun(r sqlc.Run) Run {
	return Run{
		ID: r.ID, TaskID: domain.FormatTaskID(r.TaskID), Agent: r.Agent, Branch: r.Branch,
		SessionURL: r.SessionUrl.String, State: r.State, LeaseExpiresAt: r.LeaseExpiresAt,
		StartedAt: r.StartedAt, EndedAt: r.EndedAt.String,
		Expired: r.State == "running" && r.LeaseExpiresAt < s.now(),
	}
}

// Claim takes the next todo task (priority order, oldest first) or a given
// one, creates a running Run with a lease and moves the task to in_progress,
// all in one BEGIN IMMEDIATE transaction so concurrent Agents never get the
// same task.
func (s *Service) Claim(ctx context.Context, opts ClaimOptions) (Claimed, error) {
	if opts.Agent == "" {
		return Claimed{}, errors.New("agent is required")
	}
	if opts.Lease <= 0 {
		opts.Lease = DefaultLease
	}
	var taskID, runID int64
	err := s.tx(ctx, func(q txn) error {
		var t sqlc.Task
		var err error
		if opts.TaskID != 0 {
			t, err = q.GetTask(ctx, opts.TaskID)
			if err != nil {
				return notFound(err, "%s", domain.FormatTaskID(opts.TaskID))
			}
		} else {
			t, err = s.nextTodo(ctx, q, opts.RepositoryID)
			if err != nil {
				return err
			}
		}
		if err := domain.Transition(domain.Status(t.Status), domain.StatusInProgress, domain.TriggerClaim); err != nil {
			return fmt.Errorf("%s: %w", domain.FormatTaskID(t.ID), err)
		}
		now := s.Now()
		run, err := q.CreateRun(ctx, sqlc.CreateRunParams{
			TaskID: t.ID, Agent: opts.Agent, Branch: BranchName(t.ID, t.Title),
			SessionUrl: sqlNullString(opts.SessionURL), LeaseExpiresAt: domain.FormatTime(now.Add(opts.Lease)),
			StartedAt: domain.FormatTime(now),
		})
		if err != nil {
			return fmt.Errorf("create run: %w", err)
		}
		if err := s.setStatus(ctx, q, t, domain.StatusInProgress, "", opts.Agent, string(domain.TriggerClaim)); err != nil {
			return err
		}
		taskID, runID = t.ID, run.ID
		return nil
	})
	if err != nil {
		return Claimed{}, err
	}
	t, err := s.GetTask(ctx, taskID)
	if err != nil {
		return Claimed{}, err
	}
	r, err := s.q.GetRun(ctx, runID)
	if err != nil {
		return Claimed{}, err
	}
	return Claimed{Task: t, Run: s.toRun(r)}, nil
}

func (s *Service) nextTodo(ctx context.Context, q txn, repoID int64) (sqlc.Task, error) {
	query := `SELECT ` + taskColumns + ` FROM tasks t
LEFT JOIN priorities p ON p.repository_id = t.repository_id AND p.value = t.priority
WHERE t.status = 'todo'`
	var args []any
	if repoID != 0 {
		query += ` AND t.repository_id = ?`
		args = append(args, repoID)
	}
	query += ` ORDER BY coalesce(p.position, 1000), t.created_at, t.id LIMIT 1`
	var t sqlc.Task
	err := q.ex.QueryRowContext(ctx, query, args...).Scan(&t.ID, &t.RepositoryID, &t.Title, &t.Body, &t.Status, &t.Priority, &t.SeenAt, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNothingToClaim
	}
	return t, err
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// BranchName is fury/TASK-142-<slug of the ASCII words in the title>.
func BranchName(id int64, title string) string {
	slug := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if len(slug) > 40 {
		slug = strings.TrimRight(slug[:40], "-")
	}
	b := "fury/" + domain.FormatTaskID(id)
	if slug != "" {
		b += "-" + slug
	}
	return b
}

func init() {
	attachRunsAndPRsHook = func(s *Service, ctx context.Context, ts []*Task) error {
		return s.attachRuns(ctx, ts)
	}
}

// attachRuns adds each task's latest Run and the Stalled flag.
func (s *Service) attachRuns(ctx context.Context, ts []*Task) error {
	if len(ts) == 0 {
		return nil
	}
	idx := map[int64]*Task{}
	ids := make([]string, 0, len(ts))
	for _, t := range ts {
		idx[t.Number] = t
		ids = append(ids, fmt.Sprint(t.Number))
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, task_id, agent, branch, session_url, state, lease_expires_at, started_at, ended_at FROM runs
WHERE id IN (SELECT max(id) FROM runs WHERE task_id IN (SELECT value FROM json_each(?)) GROUP BY task_id)`,
		"["+strings.Join(ids, ",")+"]")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var r sqlc.Run
		if err := rows.Scan(&r.ID, &r.TaskID, &r.Agent, &r.Branch, &r.SessionUrl, &r.State, &r.LeaseExpiresAt, &r.StartedAt, &r.EndedAt); err != nil {
			return err
		}
		run := s.toRun(r)
		t := idx[r.TaskID]
		t.Run = &run
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, t := range ts {
		if t.Status == domain.StatusInProgress.Display() && t.Run != nil && t.Run.Expired {
			t.Stalled = !hasLivePR(t.PullRequests)
		}
	}
	return nil
}

func hasLivePR(prs []PRSummary) bool {
	for _, p := range prs {
		if p.State == "open" || p.State == "merged" {
			return true
		}
	}
	return false
}
