package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

// UpdateTaskInput changes a task's content. Nil fields stay as they are.
type UpdateTaskInput struct {
	Title        *string   `json:"title,omitempty"`
	Body         *string   `json:"body,omitempty"`
	Priority     *string   `json:"priority,omitempty"`
	Labels       *[]string `json:"labels,omitempty"` // replaces all labels
	AddLabels    []string  `json:"add_labels,omitempty"`
	RemoveLabels []string  `json:"remove_labels,omitempty"`
}

// labelChange is the Undo payload for priority and label edits.
type labelChange struct {
	Priority string   `json:"priority,omitempty"`
	Labels   []string `json:"labels"`
}

// UpdateTask edits title, body, priority and labels in one transaction.
func (s *Service) UpdateTask(ctx context.Context, id int64, cfg *config.Config, in UpdateTaskInput, actor string) (Task, error) {
	cur, err := s.GetTask(ctx, id)
	if err != nil {
		return Task{}, err
	}
	title, body, priority := cur.Title, cur.Body, cur.Priority
	if in.Title != nil {
		title = strings.TrimSpace(*in.Title)
		if title == "" {
			return Task{}, errors.New("title must not be empty")
		}
	}
	if in.Body != nil {
		body = *in.Body
	}
	if in.Priority != nil {
		priority = *in.Priority
		if !cfg.HasPriority(priority) {
			return Task{}, fmt.Errorf("unknown priority %q (want one of %s)", priority, strings.Join(cfg.Priorities.Values, ", "))
		}
	}

	labels := slices.Clone(cur.Labels)
	if in.Labels != nil {
		labels = slices.Clone(*in.Labels)
	}
	for _, r := range in.RemoveLabels {
		l, err := ParseLabel(r)
		if err != nil {
			return Task{}, err
		}
		labels = slices.DeleteFunc(labels, func(x string) bool { return x == l.Group+":"+l.Value })
	}
	var added []string
	for _, a := range in.AddLabels {
		l, err := ParseLabel(a)
		if err != nil {
			return Task{}, err
		}
		if g, ok := cfg.LabelGroup(l.Group); ok && g.Single {
			// Adding to a single-value group replaces the current value.
			labels = slices.DeleteFunc(labels, func(x string) bool { return strings.HasPrefix(x, l.Group+":") })
		}
		labels = append(labels, l.Group+":"+l.Value)
		added = append(added, l.Group+":"+l.Value)
	}
	labels = uniq(labels)
	// Only labels being introduced must exist in fury.yaml; labels the task
	// already had survive even if their definition was removed.
	var toCheck []string
	for _, l := range labels {
		if !slices.Contains(cur.Labels, l) || slices.Contains(added, l) {
			toCheck = append(toCheck, l)
		}
	}
	if _, err := checkLabels(cfg, toCheck); err != nil {
		return Task{}, err
	}
	if err := checkSingle(cfg, labels); err != nil {
		return Task{}, err
	}

	contentChanged := title != cur.Title || body != cur.Body
	metaChanged := priority != cur.Priority || !slices.Equal(sortedCopy(labels), sortedCopy(cur.Labels))
	if !contentChanged && !metaChanged {
		return cur, nil
	}
	err = s.tx(ctx, func(q txn) error {
		now := s.now()
		if contentChanged {
			if _, err := q.UpdateTaskContent(ctx, sqlc.UpdateTaskContentParams{Title: title, Body: body, UpdatedAt: now, ID: id}); err != nil {
				return err
			}
			if err := reindex(ctx, q.ex, id); err != nil {
				return err
			}
		}
		if metaChanged {
			if err := s.setMeta(ctx, q, id, priority, labels); err != nil {
				return err
			}
			if err := s.event(ctx, q, id, "meta", labelChange{Priority: cur.Priority, Labels: cur.Labels}, actor); err != nil {
				return err
			}
		}
		return q.TouchTask(ctx, sqlc.TouchTaskParams{UpdatedAt: now, ID: id})
	})
	if err != nil {
		return Task{}, err
	}
	return s.GetTask(ctx, id)
}

// setMeta replaces priority and labels.
func (s *Service) setMeta(ctx context.Context, q txn, id int64, priority string, labels []string) error {
	if _, err := q.UpdateTaskPriority(ctx, sqlc.UpdateTaskPriorityParams{Priority: priority, UpdatedAt: s.now(), ID: id}); err != nil {
		return err
	}
	if _, err := q.ex.ExecContext(ctx, `DELETE FROM task_labels WHERE task_id = ?`, id); err != nil {
		return err
	}
	for _, raw := range labels {
		l, err := ParseLabel(raw)
		if err != nil {
			return err
		}
		if err := q.AddTaskLabel(ctx, sqlc.AddTaskLabelParams{TaskID: id, GroupName: l.Group, Value: l.Value}); err != nil {
			return err
		}
	}
	return nil
}

func checkSingle(cfg *config.Config, labels []string) error {
	count := map[string]int{}
	for _, raw := range labels {
		if l, err := ParseLabel(raw); err == nil {
			count[l.Group]++
		}
	}
	for g, n := range count {
		if grp, ok := cfg.LabelGroup(g); ok && grp.Single && n > 1 {
			return fmt.Errorf("label group %q allows only one value", g)
		}
	}
	return nil
}

// AppendNote adds a note to a task. Scouts use it when they find a duplicate.
func (s *Service) AppendNote(ctx context.Context, id int64, body, actor string) (Task, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return Task{}, errors.New("note must not be empty")
	}
	if _, err := s.q.GetTask(ctx, id); err != nil {
		return Task{}, notFound(err, "%s", domain.FormatTaskID(id))
	}
	err := s.tx(ctx, func(q txn) error {
		now := s.now()
		if _, err := q.CreateTaskNote(ctx, sqlc.CreateTaskNoteParams{TaskID: id, Body: body, Author: actor, CreatedAt: now}); err != nil {
			return err
		}
		if err := q.TouchTask(ctx, sqlc.TouchTaskParams{UpdatedAt: now, ID: id}); err != nil {
			return err
		}
		return reindex(ctx, q.ex, id)
	})
	if err != nil {
		return Task{}, err
	}
	return s.GetTask(ctx, id)
}

func uniq(xs []string) []string {
	seen := map[string]bool{}
	out := xs[:0]
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

func sortedCopy(xs []string) []string {
	c := slices.Clone(xs)
	slices.Sort(c)
	return c
}
