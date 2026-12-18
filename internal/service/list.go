package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/query"
	"github.com/ktsu2i/fury/internal/store/sqlc"
)

// Sort orders a task list.
type Sort string

const (
	SortCreated  Sort = "created"  // newest first
	SortUpdated  Sort = "updated"  // most recently updated first
	SortPriority Sort = "priority" // priority order, then oldest first (claim order)
)

// ListOptions selects tasks. Where/Args come from the query package and are
// combined with AND; table alias t is tasks.
type ListOptions struct {
	RepositoryID  int64  // 0 = all repositories
	Query         string // fury's query syntax; see package query
	Where         string
	Args          []any
	IncludeClosed bool // include done and dismissed when no status filter is given
	Sort          Sort
	Limit         int
}

const taskColumns = `t.id, t.repository_id, t.title, t.body, t.status, t.priority, t.seen_at, t.created_at, t.updated_at`

// ListTasks returns tasks matching opts with labels attached (notes omitted).
func (s *Service) ListTasks(ctx context.Context, opts ListOptions) ([]Task, error) {
	var where []string
	var args []any
	if strings.TrimSpace(opts.Query) != "" {
		q, err := query.Parse(opts.Query)
		if err != nil {
			return nil, err
		}
		c, err := q.Compile(s.Now())
		if err != nil {
			return nil, err
		}
		if c.Where != "" {
			where = append(where, "("+c.Where+")")
			args = append(args, c.Args...)
		}
		if q.FiltersStatus() {
			opts.IncludeClosed = true
		}
		if opts.Sort == "" {
			opts.Sort = Sort(q.Sort())
		}
		if q.HasKey("repo") {
			opts.RepositoryID = 0
		}
	}
	if opts.RepositoryID != 0 {
		where = append(where, "t.repository_id = ?")
		args = append(args, opts.RepositoryID)
	}
	if opts.Where != "" {
		where = append(where, "("+opts.Where+")")
		args = append(args, opts.Args...)
	}
	if !opts.IncludeClosed {
		where = append(where, "t.status NOT IN ('done','dismissed')")
	}
	q := `SELECT ` + taskColumns + `, r.owner || '/' || r.name
FROM tasks t
JOIN repositories r ON r.id = t.repository_id
LEFT JOIN priorities p ON p.repository_id = t.repository_id AND p.value = t.priority`
	if len(where) > 0 {
		q += "\nWHERE " + strings.Join(where, " AND ")
	}
	switch opts.Sort {
	case SortPriority:
		q += "\nORDER BY coalesce(p.position, 1000), t.created_at, t.id"
	case SortUpdated:
		q += "\nORDER BY t.updated_at DESC, t.id DESC"
	default:
		q += "\nORDER BY t.created_at DESC, t.id DESC"
	}
	if opts.Limit > 0 {
		q += fmt.Sprintf("\nLIMIT %d", opts.Limit)
	}
	return s.queryTasks(ctx, q, args...)
}

// queryTasks runs a SELECT of taskColumns plus the repository full name and
// attaches labels, runs and PRs.
func (s *Service) queryTasks(ctx context.Context, q string, args ...any) ([]Task, error) {
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()
	var out []Task
	for rows.Next() {
		var r sqlc.Task
		var repo string
		if err := rows.Scan(&r.ID, &r.RepositoryID, &r.Title, &r.Body, &r.Status, &r.Priority, &r.SeenAt, &r.CreatedAt, &r.UpdatedAt, &repo); err != nil {
			return nil, err
		}
		out = append(out, s.toTask(r, repo))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.attachLabels(ctx, out); err != nil {
		return nil, err
	}
	ptrs := make([]*Task, len(out))
	for i := range out {
		ptrs[i] = &out[i]
	}
	if err := s.attachRunsAndPRs(ctx, ptrs); err != nil {
		return nil, err
	}
	if out == nil {
		out = []Task{}
	}
	return out, nil
}

func (s *Service) attachLabels(ctx context.Context, ts []Task) error {
	if len(ts) == 0 {
		return nil
	}
	idx := map[int64]int{}
	ids := make([]string, len(ts))
	for i, t := range ts {
		idx[t.Number] = i
		ids[i] = fmt.Sprint(t.Number)
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT task_id, group_name, value FROM task_labels
		 WHERE task_id IN (SELECT value FROM json_each(?)) ORDER BY group_name, value`,
		"["+strings.Join(ids, ",")+"]")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var g, v string
		if err := rows.Scan(&id, &g, &v); err != nil {
			return err
		}
		i := idx[id]
		ts[i].Labels = append(ts[i].Labels, g+":"+v)
	}
	return rows.Err()
}

// ParseIDs parses task ids given on the command line or in the API.
func ParseIDs(raw []string) ([]int64, error) {
	var out []int64
	for _, r := range raw {
		for _, part := range strings.FieldsFunc(r, func(c rune) bool { return c == ',' || c == ' ' }) {
			id, err := domain.ParseTaskID(part)
			if err != nil {
				return nil, err
			}
			out = append(out, id)
		}
	}
	return out, nil
}
