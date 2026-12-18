package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

// Task is a task as the CLI (--json) and the HTTP API return it.
type Task struct {
	ID           string      `json:"id"`     // TASK-142
	Number       int64       `json:"number"` // 142
	Repository   string      `json:"repository"`
	RepositoryID int64       `json:"repository_id"`
	Title        string      `json:"title"`
	Body         string      `json:"body"`
	Status       string      `json:"status"`
	Priority     string      `json:"priority"`
	Labels       []string    `json:"labels"`
	Notes        []Note      `json:"notes,omitempty"`
	Unseen       bool        `json:"unseen"`
	Updated      bool        `json:"updated"`
	SeenAt       string      `json:"seen_at,omitempty"`
	CreatedAt    string      `json:"created_at"`
	UpdatedAt    string      `json:"updated_at"`
	Run          *Run        `json:"run,omitempty"`
	PullRequests []PRSummary `json:"pull_requests,omitempty"`
	Stalled      bool        `json:"stalled,omitempty"`
}

// Note is an appended memo on a task.
type Note struct {
	ID        int64  `json:"id"`
	Body      string `json:"body"`
	Author    string `json:"author,omitempty"`
	CreatedAt string `json:"created_at"`
}

// Run and PRSummary are filled in by later milestones.
type (
	Run struct {
		ID             int64  `json:"id"`
		TaskID         string `json:"task_id"`
		Agent          string `json:"agent"`
		Branch         string `json:"branch"`
		SessionURL     string `json:"session_url,omitempty"`
		State          string `json:"state"`
		LeaseExpiresAt string `json:"lease_expires_at"`
		StartedAt      string `json:"started_at"`
		EndedAt        string `json:"ended_at,omitempty"`
		Expired        bool   `json:"expired,omitempty"`
	}
	PRSummary struct {
		Number int64  `json:"number"`
		Title  string `json:"title"`
		URL    string `json:"url"`
		State  string `json:"state"`
		Group  string `json:"group,omitempty"`
	}
)

func (s *Service) toTask(r sqlc.Task, repo string) Task {
	return Task{
		ID: domain.FormatTaskID(r.ID), Number: r.ID, Repository: repo, RepositoryID: r.RepositoryID,
		Title: r.Title, Body: r.Body, Status: domain.Status(r.Status).Display(), Priority: r.Priority,
		Labels: []string{}, Unseen: !r.SeenAt.Valid, Updated: r.SeenAt.Valid && r.SeenAt.String < r.UpdatedAt,
		SeenAt: r.SeenAt.String, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

// GetTask returns one task with its labels and notes.
func (s *Service) GetTask(ctx context.Context, id int64) (Task, error) {
	r, err := s.q.GetTask(ctx, id)
	if err != nil {
		return Task{}, notFound(err, "%s", domain.FormatTaskID(id))
	}
	repo, err := s.q.GetRepository(ctx, r.RepositoryID)
	if err != nil {
		return Task{}, err
	}
	t := s.toTask(r, repo.Owner+"/"+repo.Name)
	labels, err := s.q.ListTaskLabels(ctx, id)
	if err != nil {
		return Task{}, err
	}
	for _, l := range labels {
		t.Labels = append(t.Labels, l.GroupName+":"+l.Value)
	}
	notes, err := s.q.ListTaskNotes(ctx, id)
	if err != nil {
		return Task{}, err
	}
	for _, n := range notes {
		t.Notes = append(t.Notes, Note{ID: n.ID, Body: n.Body, Author: n.Author, CreatedAt: n.CreatedAt})
	}
	if err := s.attachRunsAndPRs(ctx, []*Task{&t}); err != nil {
		return Task{}, err
	}
	return t, nil
}

// attachRunsAndPRs is replaced as runs and PR sync are implemented.
var attachRunsAndPRsHook func(s *Service, ctx context.Context, ts []*Task) error

func (s *Service) attachRunsAndPRs(ctx context.Context, ts []*Task) error {
	if attachRunsAndPRsHook == nil {
		return nil
	}
	return attachRunsAndPRsHook(s, ctx, ts)
}

// CreateTaskInput is what a new task is made from (flags, JSON or Markdown).
type CreateTaskInput struct {
	Title    string   `json:"title"`
	Body     string   `json:"body"`
	Labels   []string `json:"labels"`
	Priority string   `json:"priority"`
	Status   string   `json:"status"`
}

// Label is a parsed group:value pair.
type Label struct{ Group, Value string }

// ParseLabel splits "type:bug".
func ParseLabel(s string) (Label, error) {
	g, v, ok := strings.Cut(strings.TrimSpace(s), ":")
	if !ok || g == "" || v == "" {
		return Label{}, fmt.Errorf("invalid label %q (want group:value, e.g. type:bug)", s)
	}
	return Label{Group: strings.ToLower(g), Value: strings.ToLower(v)}, nil
}

// checkLabels validates labels against the config, including single groups.
func checkLabels(cfg *config.Config, raw []string) ([]Label, error) {
	var out []Label
	count := map[string]int{}
	var errs []error
	for _, s := range raw {
		l, err := ParseLabel(s)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if err := cfg.CheckLabel(l.Group, l.Value); err != nil {
			errs = append(errs, err)
			continue
		}
		count[l.Group]++
		out = append(out, l)
	}
	for g, n := range count {
		if grp, _ := cfg.LabelGroup(g); grp.Single && n > 1 {
			errs = append(errs, fmt.Errorf("label group %q allows only one value", g))
		}
	}
	return out, errors.Join(errs...)
}

// CreateTask validates input against the repository config and stores it.
func (s *Service) CreateTask(ctx context.Context, repo Repository, cfg *config.Config, in CreateTaskInput, actor string) (Task, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return Task{}, errors.New("title is required")
	}
	if in.Priority == "" {
		in.Priority = cfg.Priorities.Default
	}
	if !cfg.HasPriority(in.Priority) {
		return Task{}, fmt.Errorf("unknown priority %q (want one of %s)", in.Priority, strings.Join(cfg.Priorities.Values, ", "))
	}
	status := domain.StatusInbox
	if in.Status != "" {
		st, err := domain.ParseStatus(in.Status)
		if err != nil {
			return Task{}, err
		}
		if st != domain.StatusInbox && st != domain.StatusTodo {
			return Task{}, fmt.Errorf("a new task must be inbox or todo, not %s", st.Display())
		}
		status = st
	}
	if strings.TrimSpace(in.Body) == "" && cfg.Template != "" {
		in.Body = cfg.Template
	}
	labels, err := checkLabels(cfg, in.Labels)
	if err != nil {
		return Task{}, err
	}

	var id int64
	err = s.tx(ctx, func(q txn) error {
		now := s.now()
		t, err := q.CreateTask(ctx, sqlc.CreateTaskParams{
			RepositoryID: repo.ID, Title: in.Title, Body: in.Body, Status: string(status),
			Priority: in.Priority, CreatedAt: now, UpdatedAt: now,
		})
		if err != nil {
			return fmt.Errorf("create task: %w", err)
		}
		id = t.ID
		for _, l := range labels {
			if err := q.AddTaskLabel(ctx, sqlc.AddTaskLabelParams{TaskID: id, GroupName: l.Group, Value: l.Value}); err != nil {
				return err
			}
		}
		if err := reindex(ctx, q.ex, id); err != nil {
			return err
		}
		return s.event(ctx, q, id, "create", nil, actor)
	})
	if err != nil {
		return Task{}, err
	}
	return s.GetTask(ctx, id)
}

// event records an operation; payload holds what Undo needs.
func (s *Service) event(ctx context.Context, q txn, taskID int64, kind string, payload any, actor string) error {
	b := []byte("{}")
	if payload != nil {
		var err error
		if b, err = json.Marshal(payload); err != nil {
			return err
		}
	}
	_, err := q.InsertEvent(ctx, sqlc.InsertEventParams{
		TaskID: sqlNullInt(taskID), Kind: kind, Payload: string(b), Actor: actor, CreatedAt: s.now(), Batch: q.batch,
	})
	return err
}
