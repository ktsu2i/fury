package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

// ErrNothingToUndo means the actor has no triage action left to revert.
var ErrNothingToUndo = errors.New("nothing to undo")

// UndoResult lists the tasks an Undo touched.
type UndoResult struct {
	Tasks []Task `json:"tasks"`
}

// Undo reverts the actor's most recent triage (approve, dismiss, requeue,
// priority or label change), including every task of a batch operation.
func (s *Service) Undo(ctx context.Context, actor string) (UndoResult, error) {
	var touched []int64
	err := s.tx(ctx, func(q txn) error {
		last, err := q.LastUndoableEvent(ctx, actor)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNothingToUndo
		}
		if err != nil {
			return err
		}
		events := []sqlc.Event{last}
		if last.Batch != "" {
			if events, err = q.EventsInBatch(ctx, sqlc.EventsInBatchParams{Batch: last.Batch, Actor: actor}); err != nil {
				return err
			}
		}
		for _, ev := range events {
			if !ev.TaskID.Valid {
				continue
			}
			t, err := q.GetTask(ctx, ev.TaskID.Int64)
			if err != nil {
				return err
			}
			switch {
			case strings.HasPrefix(ev.Kind, "status:"):
				var ch statusChange
				if err := json.Unmarshal([]byte(ev.Payload), &ch); err != nil {
					return err
				}
				if t.Status != ch.To {
					return fmt.Errorf("%s changed since (now %s); cannot undo", domain.FormatTaskID(t.ID), domain.Status(t.Status).Display())
				}
				from := domain.Status(ch.From)
				if err := domain.Transition(domain.Status(t.Status), from, domain.TriggerUndo); err != nil {
					return fmt.Errorf("%s: %w", domain.FormatTaskID(t.ID), err)
				}
				if _, err := q.UpdateTaskStatus(ctx, sqlc.UpdateTaskStatusParams{Status: string(from), UpdatedAt: s.now(), ID: t.ID}); err != nil {
					return err
				}
				if ch.NoteID != 0 {
					if err := q.DeleteTaskNote(ctx, ch.NoteID); err != nil {
						return err
					}
					if err := reindex(ctx, q.ex, t.ID); err != nil {
						return err
					}
				}
			case ev.Kind == "meta":
				var ch labelChange
				if err := json.Unmarshal([]byte(ev.Payload), &ch); err != nil {
					return err
				}
				if err := s.setMeta(ctx, q, t.ID, ch.Priority, ch.Labels); err != nil {
					return err
				}
			}
			if err := q.MarkEventUndone(ctx, sqlc.MarkEventUndoneParams{UndoneAt: sqlNullString(s.now()), ID: ev.ID}); err != nil {
				return err
			}
			touched = append(touched, t.ID)
		}
		return nil
	})
	if err != nil {
		return UndoResult{}, err
	}
	res := UndoResult{Tasks: []Task{}}
	for _, id := range touched {
		t, err := s.GetTask(ctx, id)
		if err != nil {
			return res, err
		}
		res.Tasks = append(res.Tasks, t)
	}
	return res, nil
}

// ToggleChecklist checks or unchecks the n-th (0-based) "- [ ]" item of the
// body. It is the only body edit the Web UI makes.
func (s *Service) ToggleChecklist(ctx context.Context, id int64, index int, checked bool) (Task, error) {
	err := s.tx(ctx, func(q txn) error {
		t, err := q.GetTask(ctx, id)
		if err != nil {
			return notFound(err, "%s", domain.FormatTaskID(id))
		}
		body, err := domain.SetChecklistItem(t.Body, index, checked)
		if err != nil {
			return err
		}
		if _, err := q.UpdateTaskContent(ctx, sqlc.UpdateTaskContentParams{Title: t.Title, Body: body, UpdatedAt: s.now(), ID: id}); err != nil {
			return err
		}
		return reindex(ctx, q.ex, id)
	})
	if err != nil {
		return Task{}, err
	}
	return s.GetTask(ctx, id)
}
