package service

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/domain"
)

type CreateTaskInput struct {
	Title    string   `json:"title"`
	Body     string   `json:"body"`
	Repo     string   `json:"repo"`
	Status   string   `json:"status"`
	Priority string   `json:"priority"`
	Labels   []string `json:"labels"`
}

type Checklist struct {
	Line    int
	Checked bool
}

type Edit struct {
	IDs                    []string
	Title, Body            *string
	Status, Priority, Note string
	Author                 string
	Add, Remove            []string
	Checklist              *Checklist
	Revisions              map[string]string
	Repo                   string
}

func metadata(cfg *config.Config, t *Task, priority string, add, remove []string) error {
	if priority != "" {
		if !cfg.HasPriority(priority) {
			return invalid(fmt.Errorf("unknown priority %q", priority))
		}
		t.Priority = priority
	}
	t.Labels = slices.DeleteFunc(slices.Clone(t.Labels), func(l string) bool { return slices.Contains(remove, l) })
	for _, label := range add {
		group, value, _ := strings.Cut(label, ":")
		if err := cfg.CheckLabel(group, value); err != nil {
			return invalid(err)
		}
		g, _ := cfg.LabelGroup(group)
		if g.Single {
			t.Labels = slices.DeleteFunc(t.Labels, func(l string) bool { return strings.HasPrefix(l, group+":") })
		}
		if !slices.Contains(t.Labels, label) {
			t.Labels = append(t.Labels, label)
		}
	}
	return nil
}

func (s *Service) actor() string {
	email, _ := s.git("config", "user.email")
	return strings.NewReplacer("\n", " ", "\r", " ").Replace(cmp.Or(email, os.Getenv("USER"), os.Getenv("USERNAME"), "local"))
}

func trailer(actor, op string, ids []string) string {
	return fmt.Sprintf("fury: %s %s\n\nFury-Actor: %s\nFury-Operation: %s\nFury-IDs: %s\n", op, strings.Join(ids, ", "), actor, op, strings.Join(ids, ","))
}

func (s *Service) begin(cfg *config.Config) (string, map[string]document, error) {
	var head string
	if cfg.Git.AutoCommit {
		h, err := s.head()
		if err != nil {
			return "", nil, err
		}
		head = h
	}
	docs, problems, err := s.scan()
	return head, docs, cmp.Or(err, errors.Join(problems...))
}

func (s *Service) Create(in CreateTaskInput) (Task, error) {
	var d document
	if strings.TrimSpace(in.Title) == "" {
		return Task{}, invalid(errors.New("title required"))
	}
	cfg, err := s.Config()
	if err != nil {
		return Task{}, err
	}
	if in.Repo != "" {
		repo, err := config.ParseRepoRef(in.Repo)
		if err != nil {
			return Task{}, invalid(err)
		}
		d.Repository = repo.FullName()
	}
	d.Title = in.Title
	d.Body = cmp.Or(in.Body, cfg.Template)
	d.Status = cmp.Or(in.Status, "inbox")
	if d.Status != "inbox" && d.Status != "todo" {
		return Task{}, invalid(errors.New("initial status must be inbox or todo"))
	}
	if err := metadata(cfg, &d.Task, cmp.Or(in.Priority, cfg.Priorities.Default), in.Labels, nil); err != nil {
		return Task{}, err
	}
	unlock, err := s.lock()
	if err != nil {
		return Task{}, err
	}
	defer unlock()
	actor := s.actor()
	for {
		head, docs, err := s.begin(cfg)
		if err != nil {
			return Task{}, err
		}
		var last int64
		for id := range docs {
			n, _ := domain.ParseTaskID(id)
			last = max(last, n)
		}
		if last == math.MaxInt64 {
			return Task{}, errors.New("task numbers exhausted")
		}
		d.ID = domain.FormatTaskID(last + 1)
		d.CreatedAt = domain.FormatTime(time.Now())
		d.UpdatedAt = d.CreatedAt
		d.raw, err = d.render()
		if err != nil {
			return Task{}, err
		}
		err = s.persist(cfg, head, []change{{after: d}}, trailer(actor, "create", []string{d.ID}))
		if errors.Is(err, errCollision) {
			continue
		}
		if err != nil {
			return Task{}, err
		}
		saved, err := parse(d.raw)
		return saved.Task, err
	}
}

type fields struct {
	Status   string    `json:",omitempty"`
	Priority string    `json:",omitempty"`
	Labels   *[]string `json:",omitempty"`
}

type delta struct {
	ID            string
	Before, After fields
}

func diff(a, b Task) fields {
	var f fields
	if a.Status != b.Status {
		f.Status = a.Status
	}
	if a.Priority != b.Priority {
		f.Priority = a.Priority
	}
	if !slices.Equal(a.Labels, b.Labels) {
		if a.Labels == nil {
			a.Labels = []string{}
		}
		f.Labels = &a.Labels
	}
	return f
}

func (d delta) restore(t *Task) error {
	if (d.After.Status != "" && d.After.Status != t.Status) || (d.After.Priority != "" && d.After.Priority != t.Priority) || (d.After.Labels != nil && !slices.Equal(*d.After.Labels, t.Labels)) {
		return conflict(fmt.Errorf("%s changed since triage", t.ID))
	}
	t.Status = cmp.Or(d.Before.Status, t.Status)
	t.Priority = cmp.Or(d.Before.Priority, t.Priority)
	if d.Before.Labels != nil {
		t.Labels = *d.Before.Labels
	}
	return nil
}

func (e Edit) apply(cfg *config.Config, d *document) error {
	if e.Title != nil {
		if strings.TrimSpace(*e.Title) == "" {
			return invalid(errors.New("title required"))
		}
		d.Title = *e.Title
	}
	if e.Status != "" {
		st, err := domain.ParseStatus(e.Status)
		if err != nil {
			return invalid(err)
		}
		d.Status = string(st)
	}
	if err := metadata(cfg, &d.Task, e.Priority, e.Add, e.Remove); err != nil {
		return err
	}
	if e.Body != nil {
		d.Body = *e.Body
	}
	if e.Checklist != nil {
		b, err := domain.SetChecklistItem(d.Body, e.Checklist.Line, e.Checklist.Checked)
		if err != nil {
			return invalid(err)
		}
		d.Body = b
	}
	if e.Note != "" {
		if d.marker == "" {
			d.marker = "<!-- fury:notes -->\n"
		}
		if !strings.HasSuffix(d.marker, "\n") {
			d.marker += "\n"
		}
		if d.Notes != "" && !strings.HasSuffix(d.Notes, "\n") {
			d.Notes += "\n"
		}
		heading := time.Now().Format("2006-01-02 15:04")
		if author := strings.Join(strings.Fields(e.Author), " "); author != "" {
			heading += " · " + author
		}
		d.Notes += fmt.Sprintf("### %s\n%s\n", heading, e.Note)
	}
	if d.marker != "" && d.Body != "" && !strings.HasSuffix(d.Body, "\n") {
		d.Body += "\n"
	}
	return nil
}

// Var so tests can lower it without making hundreds of commits.
var undoLimit = 100

func (s *Service) Edit(e Edit) ([]Task, error) { return s.update(e, false) }
func (s *Service) Undo() ([]Task, error)       { return s.update(Edit{}, true) }

// Undo is local to this worktree and actor. Save only changed triage fields
// so subsequent edits to other fields survive the inverse operation.
func (s *Service) update(e Edit, undo bool) ([]Task, error) {
	unlock, err := s.lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	actor := s.actor()
	journal := filepath.Join(s.gitdir, fmt.Sprintf("fury-undo-%x.json", sha256.Sum256([]byte(actor))))
	raw, err := os.ReadFile(journal)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	var history [][]delta
	if raw != nil {
		if err = json.Unmarshal(raw, &history); err != nil {
			return nil, err
		}
	}
	var batch []delta
	op := "edit"
	if undo {
		if len(history) == 0 {
			return nil, conflict(errors.New("nothing to undo"))
		}
		op = "undo"
		batch = history[len(history)-1]
		history = history[:len(history)-1]
		for _, d := range batch {
			e.IDs = append(e.IDs, d.ID)
		}
	} else if len(e.IDs) == 0 || len(e.IDs) > 1 && (e.Status == "" || e.Title != nil || e.Body != nil || e.Priority != "" || e.Note != "" || len(e.Add)+len(e.Remove) > 0 || e.Checklist != nil) {
		return nil, invalid(errors.New("multiple IDs require a status-only edit"))
	}
	cfg, err := s.Config()
	if err != nil {
		return nil, err
	}
	head, docs, err := s.begin(cfg)
	if err != nil {
		return nil, err
	}
	var changes []change
	var ids []string
	var result []Task
	for i, key := range e.IDs {
		n, err := domain.ParseTaskID(key)
		if err != nil {
			return nil, invalid(err)
		}
		id := domain.FormatTaskID(n)
		original, ok := docs[id]
		if !ok || e.Repo != "" && !strings.EqualFold(original.Repository, e.Repo) {
			return nil, notFound(fmt.Errorf("%s not found", id))
		}
		delete(docs, id)
		if rev := e.Revisions[id]; rev != "" && rev != original.Revision {
			return nil, conflict(fmt.Errorf("%s changed externally, reload first", id))
		}
		d := original
		if undo {
			err = batch[i].restore(&d.Task)
		} else {
			err = e.apply(cfg, &d)
		}
		if err != nil {
			return nil, err
		}
		before := diff(original.Task, d.Task)
		if before != (fields{}) {
			if !undo {
				batch = append(batch, delta{id, before, diff(d.Task, original.Task)})
				op = "triage"
			}
		} else if original.Title == d.Title && original.Body == d.Body && original.Notes == d.Notes {
			result = append(result, original.Task)
			continue
		}
		d.UpdatedAt = domain.FormatTime(time.Now())
		data, err := d.render()
		if err != nil {
			return nil, err
		}
		d, err = parse(data)
		if err != nil {
			return nil, err
		}
		changes = append(changes, change{original, d})
		ids = append(ids, id)
		result = append(result, d.Task)
	}
	if len(changes) == 0 {
		return result, nil
	}
	if err = s.persist(cfg, head, changes, trailer(actor, op, ids)); err != nil {
		return nil, err
	}
	if len(batch) > 0 {
		if !undo {
			history = append(history, batch)
			history = history[max(0, len(history)-undoLimit):]
		}
		data, _ := json.Marshal(history) // deltas contain only strings and slices
		if err = save(journal, raw, data); err != nil {
			return nil, fmt.Errorf("saved %v, undo history failed: %w", ids, err)
		}
	}
	return result, nil
}
