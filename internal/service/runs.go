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
		// PRs first: whether a task is stalled depends on them.
		if err := s.attachPRs(ctx, ts); err != nil {
			return err
		}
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
		if t.Status == domain.StatusInProgress.Display() {
			live := t.Run != nil && t.Run.State == "running" && !t.Run.Expired
			t.Stalled = !live && !hasLivePR(t.PullRequests)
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

// ResolveRun finds a Run by its number, or the active (else latest) Run of a
// task given as TASK-142.
func (s *Service) ResolveRun(ctx context.Context, ref string) (Run, error) {
	ref = strings.TrimSpace(ref)
	if strings.HasPrefix(strings.ToUpper(ref), domain.TaskIDPrefix) {
		id, err := domain.ParseTaskID(ref)
		if err != nil {
			return Run{}, err
		}
		var rid int64
		err = s.db.QueryRowContext(ctx, `SELECT id FROM runs WHERE task_id = ? ORDER BY state = 'running' DESC, id DESC LIMIT 1`, id).Scan(&rid)
		if err != nil {
			return Run{}, notFound(err, "run of %s", ref)
		}
		ref = fmt.Sprint(rid)
	}
	var id int64
	if _, err := fmt.Sscan(strings.TrimPrefix(ref, "#"), &id); err != nil {
		return Run{}, fmt.Errorf("invalid run %q (want a run number or TASK-142)", ref)
	}
	r, err := s.q.GetRun(ctx, id)
	if err != nil {
		return Run{}, notFound(err, "run %d", id)
	}
	return s.toRun(r), nil
}

// UpdateRunInput changes a running Run.
type UpdateRunInput struct {
	SessionURL *string
	Extend     time.Duration // > 0: the lease ends this long from now
}

// UpdateRun records the session URL and/or extends the lease.
func (s *Service) UpdateRun(ctx context.Context, id int64, in UpdateRunInput) (Run, error) {
	var out sqlc.Run
	err := s.tx(ctx, func(q txn) error {
		r, err := q.GetRun(ctx, id)
		if err != nil {
			return notFound(err, "run %d", id)
		}
		if r.State != "running" {
			return fmt.Errorf("run %d is %s, not running", id, r.State)
		}
		if in.SessionURL != nil {
			if r, err = q.UpdateRunSession(ctx, sqlc.UpdateRunSessionParams{SessionUrl: sqlNullString(*in.SessionURL), ID: id}); err != nil {
				return err
			}
		}
		if in.Extend > 0 {
			if r, err = q.ExtendRunLease(ctx, sqlc.ExtendRunLeaseParams{LeaseExpiresAt: domain.FormatTime(s.Now().Add(in.Extend)), ID: id}); err != nil {
				return err
			}
		}
		out = r
		return q.TouchTask(ctx, sqlc.TouchTaskParams{UpdatedAt: s.now(), ID: r.TaskID})
	})
	if err != nil {
		return Run{}, err
	}
	return s.toRun(out), nil
}

// FinishRun ends a Run whose work is done. The task stays in progress until
// its PR is detected; without a PR it shows as stalled.
func (s *Service) FinishRun(ctx context.Context, id int64, note, actor string) (Run, error) {
	return s.endRun(ctx, id, "finished", note, actor)
}

// ReleaseRun gives the task back: the Run ends and the task returns to todo.
func (s *Service) ReleaseRun(ctx context.Context, id int64, note, actor string) (Run, error) {
	return s.endRun(ctx, id, "released", note, actor)
}

func (s *Service) endRun(ctx context.Context, id int64, state, note, actor string) (Run, error) {
	var out sqlc.Run
	err := s.tx(ctx, func(q txn) error {
		r, err := q.GetRun(ctx, id)
		if err != nil {
			return notFound(err, "run %d", id)
		}
		if r.State != "running" {
			return fmt.Errorf("run %d is already %s", id, r.State)
		}
		if out, err = q.EndRun(ctx, sqlc.EndRunParams{State: state, EndedAt: sqlNullString(s.now()), ID: id}); err != nil {
			return err
		}
		t, err := q.GetTask(ctx, r.TaskID)
		if err != nil {
			return err
		}
		if state == "released" && domain.Status(t.Status) == domain.StatusInProgress {
			return s.setStatus(ctx, q, t, domain.StatusTodo, note, actor, string(domain.TriggerRelease))
		}
		if strings.TrimSpace(note) != "" {
			if _, err := q.CreateTaskNote(ctx, sqlc.CreateTaskNoteParams{TaskID: t.ID, Body: strings.TrimSpace(note), Author: actor, CreatedAt: s.now()}); err != nil {
				return err
			}
			if err := reindex(ctx, q.ex, t.ID); err != nil {
				return err
			}
		}
		return q.TouchTask(ctx, sqlc.TouchTaskParams{UpdatedAt: s.now(), ID: t.ID})
	})
	if err != nil {
		return Run{}, err
	}
	return s.toRun(out), nil
}

// RunWithTask is a Run in a run list.
type RunWithTask struct {
	Run        `tstype:",extends"`
	TaskTitle  string `json:"task_title"`
	Repository string `json:"repository"`
	TaskStatus string `json:"task_status"`
}

// ListRuns lists runs, newest first. active limits to running ones.
func (s *Service) ListRuns(ctx context.Context, active bool, repoID int64, limit int) ([]RunWithTask, error) {
	q := `SELECT ru.id, ru.task_id, ru.agent, ru.branch, ru.session_url, ru.state, ru.lease_expires_at, ru.started_at, ru.ended_at,
       t.title, r.owner || '/' || r.name, t.status
FROM runs ru JOIN tasks t ON t.id = ru.task_id JOIN repositories r ON r.id = t.repository_id WHERE 1=1`
	var args []any
	if active {
		q += ` AND ru.state = 'running'`
	}
	if repoID != 0 {
		q += ` AND t.repository_id = ?`
		args = append(args, repoID)
	}
	q += ` ORDER BY ru.id DESC`
	if limit > 0 {
		q += fmt.Sprintf(` LIMIT %d`, limit)
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RunWithTask{}
	for rows.Next() {
		var r sqlc.Run
		var x RunWithTask
		if err := rows.Scan(&r.ID, &r.TaskID, &r.Agent, &r.Branch, &r.SessionUrl, &r.State, &r.LeaseExpiresAt, &r.StartedAt, &r.EndedAt,
			&x.TaskTitle, &x.Repository, &x.TaskStatus); err != nil {
			return nil, err
		}
		x.Run = s.toRun(r)
		x.TaskStatus = domain.Status(x.TaskStatus).Display()
		out = append(out, x)
	}
	return out, rows.Err()
}
