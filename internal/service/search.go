package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// SearchOptions is a full-text search over title, body and notes. Unlike
// ListTasks it includes done and dismissed tasks, so that Agents find
// duplicates of work already finished or rejected.
type SearchOptions struct {
	Words        []string // ANDed unless Any
	Any          bool
	File         string // a path mentioned in the body or notes
	RepositoryID int64
	Limit        int
}

// SearchTasks returns matching tasks, best match first.
func (s *Service) SearchTasks(ctx context.Context, opts SearchOptions) ([]Task, error) {
	var long, short []string
	for _, w := range opts.Words {
		for f := range strings.FieldsSeq(w) {
			if utf8.RuneCountInString(f) >= 3 {
				long = append(long, f)
			} else {
				short = append(short, f)
			}
		}
	}
	if len(long) == 0 && len(short) == 0 && opts.File == "" {
		return nil, errors.New("give search words or --file")
	}
	join := " AND "
	if opts.Any {
		join = " OR "
	}

	var conds []string
	var args []any
	from := "FROM tasks t JOIN repositories r ON r.id = t.repository_id"
	order := "t.updated_at DESC"
	if len(long) > 0 {
		phrases := make([]string, len(long))
		for i, w := range long {
			phrases[i] = `"` + strings.ReplaceAll(w, `"`, `""`) + `"`
		}
		// Title matches weigh more than body or notes.
		from += " LEFT JOIN (SELECT rowid, bm25(task_search, 10.0, 1.0, 1.0) AS score FROM task_search WHERE task_search MATCH ?) m ON m.rowid = t.id"
		args = append(args, strings.Join(phrases, join))
		conds = append(conds, "m.rowid IS NOT NULL")
		order = "coalesce(m.score, 0), " + order
	}
	for _, w := range short {
		like := "%" + likeEscape(w) + "%"
		conds = append(conds, `(t.title LIKE ? ESCAPE '\' OR t.body LIKE ? ESCAPE '\' OR EXISTS (SELECT 1 FROM task_notes n WHERE n.task_id = t.id AND n.body LIKE ? ESCAPE '\'))`)
		args = append(args, like, like, like)
	}
	var where []string
	if len(conds) > 0 {
		where = append(where, "("+strings.Join(conds, join)+")")
	}
	if opts.File != "" {
		like := "%" + likeEscape(opts.File) + "%"
		where = append(where, `(t.body LIKE ? ESCAPE '\' OR EXISTS (SELECT 1 FROM task_notes n WHERE n.task_id = t.id AND n.body LIKE ? ESCAPE '\'))`)
		args = append(args, like, like)
	}
	if opts.RepositoryID != 0 {
		where = append(where, "t.repository_id = ?")
		args = append(args, opts.RepositoryID)
	}
	q := "SELECT " + taskColumns + ", r.owner || '/' || r.name " + from + " WHERE " + strings.Join(where, " AND ") + " ORDER BY " + order
	if opts.Limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", opts.Limit)
	}
	return s.queryTasks(ctx, q, args...)
}

func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
