package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

// statusChange is the Undo payload for a status change.
type statusChange struct {
	From   string `json:"from"`
	To     string `json:"to"`
	NoteID int64  `json:"note_id,omitempty"`
	SeenAt string `json:"seen_at,omitempty"`
}

// Approve moves tasks to todo. All ids are checked before any is changed.
func (s *Service) Approve(ctx context.Context, ids []int64, actor string) ([]Task, error) {
	return s.triage(ctx, ids, domain.StatusTodo, domain.TriggerApprove, "", actor)
}

// Dismiss moves tasks to dismissed, recording the reason as a note.
func (s *Service) Dismiss(ctx context.Context, ids []int64, note, actor string) ([]Task, error) {
	return s.triage(ctx, ids, domain.StatusDismissed, domain.TriggerDismiss, note, actor)
}

// Requeue sends a task back to todo (stalled runs, closed PRs, revived dismissals).
func (s *Service) Requeue(ctx context.Context, ids []int64, actor string) ([]Task, error) {
	return s.triage(ctx, ids, domain.StatusTodo, domain.TriggerRequeue, "", actor)
}

func (s *Service) triage(ctx context.Context, ids []int64, to domain.Status, by domain.Trigger, note, actor string) ([]Task, error) {
	if len(ids) == 0 {
		return nil, errors.New("no task ids given")
	}
	err := s.tx(ctx, func(q txn) error {
		var errs []error
		for _, id := range ids {
			t, err := q.GetTask(ctx, id)
			if err != nil {
				errs = append(errs, notFound(err, "%s", domain.FormatTaskID(id)))
				continue
			}
			from := domain.Status(t.Status)
			if from == to {
				continue
			}
			if err := domain.Transition(from, to, by); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", domain.FormatTaskID(id), err))
			}
		}
		if err := errors.Join(errs...); err != nil {
			return err
		}
		for _, id := range ids {
			t, _ := q.GetTask(ctx, id)
			if domain.Status(t.Status) == to {
				continue
			}
			if by == domain.TriggerRequeue {
				// The task goes back to the queue: free it for the next claim.
				if run, err := q.GetActiveRunForTask(ctx, t.ID); err == nil {
					if _, err := q.EndRun(ctx, sqlc.EndRunParams{State: "released", EndedAt: sqlNullString(s.now()), ID: run.ID}); err != nil {
						return err
					}
				}
			}
			if err := s.setStatus(ctx, q, t, to, note, actor, string(by)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(ids))
	for _, id := range ids {
		t, err := s.GetTask(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

// setStatus writes a status change, an optional note and the Undo event.
// Triage by a person also marks the task seen.
func (s *Service) setStatus(ctx context.Context, q txn, t sqlc.Task, to domain.Status, note, actor, kind string) error {
	now := s.now()
	ch := statusChange{From: t.Status, To: string(to), SeenAt: t.SeenAt.String}
	if _, err := q.UpdateTaskStatus(ctx, sqlc.UpdateTaskStatusParams{Status: string(to), UpdatedAt: now, ID: t.ID}); err != nil {
		return err
	}
	if strings.TrimSpace(note) != "" {
		n, err := q.CreateTaskNote(ctx, sqlc.CreateTaskNoteParams{TaskID: t.ID, Body: strings.TrimSpace(note), Author: actor, CreatedAt: now})
		if err != nil {
			return err
		}
		ch.NoteID = n.ID
		if err := reindex(ctx, q.ex, t.ID); err != nil {
			return err
		}
	}
	switch kind {
	case string(domain.TriggerApprove), string(domain.TriggerDismiss), string(domain.TriggerRequeue):
		if err := q.SetTaskSeen(ctx, sqlc.SetTaskSeenParams{SeenAt: sqlNullString(now), ID: t.ID}); err != nil {
			return err
		}
	}
	return s.event(ctx, q, t.ID, "status:"+kind, ch, actor)
}

// MarkSeen marks tasks as read (or unread with seen=false).
func (s *Service) MarkSeen(ctx context.Context, ids []int64, seen bool) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	n := 0
	err := s.tx(ctx, func(q txn) error {
		val := sqlNullString("")
		if seen {
			val = sqlNullString(s.now())
		}
		for _, id := range ids {
			if _, err := q.GetTask(ctx, id); err != nil {
				return notFound(err, "%s", domain.FormatTaskID(id))
			}
			if err := q.SetTaskSeen(ctx, sqlc.SetTaskSeenParams{SeenAt: val, ID: id}); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}
