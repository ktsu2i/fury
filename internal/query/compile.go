package query

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ktsu2i/fury/internal/domain"
)

// SQL is a compiled WHERE clause and its arguments.
type SQL struct {
	Where string
	Args  []any
}

// StalledSQL is the condition for is:stalled: the task is in progress, no
// Run holds a live lease (it expired, or the Run finished), and the task has
// no open or merged PR. ? is the current time.
const StalledSQL = `(t.status = 'in_progress' AND NOT EXISTS (
  SELECT 1 FROM runs ru WHERE ru.task_id = t.id AND ru.state = 'running' AND ru.lease_expires_at >= ?
) AND NOT EXISTS (
  SELECT 1 FROM task_pull_requests tp JOIN pull_requests pr ON pr.id = tp.pr_id
  WHERE tp.task_id = t.id AND pr.state IN ('open','merged')
))`

// Compile turns the query into SQL. now anchors relative dates (today, 7d)
// in its location.
func (q *Query) Compile(now time.Time) (SQL, error) {
	var parts []string
	var args []any
	for _, t := range q.Terms {
		cond, a, err := compileTerm(t, now)
		if err != nil {
			return SQL{}, err
		}
		if cond == "" {
			continue
		}
		if t.Neg {
			cond = "NOT " + cond
		}
		parts = append(parts, cond)
		args = append(args, a...)
	}
	return SQL{Where: strings.Join(parts, " AND "), Args: args}, nil
}

func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func compileTerm(t Term, now time.Time) (string, []any, error) {
	switch t.Key {
	case "":
		return compileText(t.Text)
	case "sort":
		return "", nil, nil
	case "repo":
		var conds []string
		var args []any
		for _, v := range t.Values {
			if strings.Contains(v, "/") {
				conds = append(conds, "(r2.owner || '/' || r2.name) = ?")
			} else {
				conds = append(conds, "r2.name = ?")
			}
			args = append(args, v)
		}
		return "(t.repository_id IN (SELECT r2.id FROM repositories r2 WHERE " + strings.Join(conds, " OR ") + "))", args, nil
	case "status":
		var args []any
		for _, v := range t.Values {
			st, err := domain.ParseStatus(v)
			if err != nil {
				return "", nil, err
			}
			args = append(args, string(st))
		}
		return "(t.status IN (" + placeholders(len(args)) + "))", args, nil
	case "priority":
		args := make([]any, len(t.Values))
		for i, v := range t.Values {
			args[i] = strings.ToLower(v)
		}
		return "(t.priority IN (" + placeholders(len(args)) + "))", args, nil
	case "id":
		var args []any
		for _, v := range t.Values {
			id, err := domain.ParseTaskID(v)
			if err != nil {
				return "", nil, err
			}
			args = append(args, id)
		}
		return "(t.id IN (" + placeholders(len(args)) + "))", args, nil
	case "created", "updated":
		var conds []string
		var args []any
		for _, v := range t.Values {
			c, a, err := compileDate("t."+t.Key+"_at", v, now)
			if err != nil {
				return "", nil, fmt.Errorf("%s:%s: %w", t.Key, v, err)
			}
			conds = append(conds, c)
			args = append(args, a...)
		}
		return "(" + strings.Join(conds, " OR ") + ")", args, nil
	case "is":
		var conds []string
		var args []any
		for _, v := range t.Values {
			switch strings.ToLower(v) {
			case "unseen":
				conds = append(conds, "t.seen_at IS NULL")
			case "seen":
				conds = append(conds, "t.seen_at IS NOT NULL")
			case "updated":
				conds = append(conds, "(t.seen_at IS NOT NULL AND t.seen_at < t.updated_at)")
			case "open":
				conds = append(conds, "t.status NOT IN ('done','dismissed')")
			case "closed":
				conds = append(conds, "t.status IN ('done','dismissed')")
			case "stalled":
				conds = append(conds, StalledSQL)
				args = append(args, domain.FormatTime(now))
			}
		}
		return "(" + strings.Join(conds, " OR ") + ")", args, nil
	default: // label group
		var args []any
		args = append(args, strings.ToLower(t.Key))
		for _, v := range t.Values {
			args = append(args, strings.ToLower(v))
		}
		return "(EXISTS (SELECT 1 FROM task_labels l WHERE l.task_id = t.id AND l.group_name = ? AND l.value IN (" +
			placeholders(len(t.Values)) + ")))", args, nil
	}
}

// compileText searches title, body and notes. Trigram FTS needs at least 3
// characters; shorter words fall back to LIKE.
func compileText(text string) (string, []any, error) {
	if utf8.RuneCountInString(text) >= 3 {
		return "(t.id IN (SELECT rowid FROM task_search WHERE task_search MATCH ?))", []any{ftsPhrase(text)}, nil
	}
	like := "%" + escapeLike(text) + "%"
	return `(t.title LIKE ? ESCAPE '\' OR t.body LIKE ? ESCAPE '\' OR EXISTS (SELECT 1 FROM task_notes n WHERE n.task_id = t.id AND n.body LIKE ? ESCAPE '\'))`,
		[]any{like, like, like}, nil
}

// ftsPhrase quotes text as one FTS5 phrase so punctuation is literal.
func ftsPhrase(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

var relPattern = regexp.MustCompile(`^(\d+)([hdwm])$`)

// compileDate handles today, yesterday, Nd/Nh/Nw/Nm (within the last N),
// >DATE, >=DATE, <DATE, <=DATE, DATE and DATE..DATE. A comparison with a
// relative value (<3d) compares the age: <3d means newer than 3 days.
func compileDate(col, v string, now time.Time) (string, []any, error) {
	day := func(t time.Time) time.Time { y, m, d := t.Date(); return time.Date(y, m, d, 0, 0, 0, 0, t.Location()) }
	f := domain.FormatTime
	if a, b, ok := strings.Cut(v, ".."); ok {
		from, err := parsePoint(a, now)
		if err != nil {
			return "", nil, err
		}
		to, err := parsePoint(b, now)
		if err != nil {
			return "", nil, err
		}
		return "(" + col + " >= ? AND " + col + " < ?)", []any{f(from), f(day(to).AddDate(0, 0, 1))}, nil
	}
	switch v {
	case "today":
		return "(" + col + " >= ?)", []any{f(day(now))}, nil
	case "yesterday":
		return "(" + col + " >= ? AND " + col + " < ?)", []any{f(day(now).AddDate(0, 0, -1)), f(day(now))}, nil
	}
	for _, op := range []string{">=", "<=", ">", "<"} {
		if rest, ok := strings.CutPrefix(v, op); ok {
			if d, ok := parseRel(rest); ok {
				// Age comparison: <3d = within 3 days, >3d = older than 3 days.
				cut := f(now.Add(-d))
				switch op {
				case "<", "<=":
					return "(" + col + " >= ?)", []any{cut}, nil
				default:
					return "(" + col + " < ?)", []any{cut}, nil
				}
			}
			p, err := parsePoint(rest, now)
			if err != nil {
				return "", nil, err
			}
			switch op {
			case ">":
				return "(" + col + " >= ?)", []any{f(day(p).AddDate(0, 0, 1))}, nil
			case ">=":
				return "(" + col + " >= ?)", []any{f(day(p))}, nil
			case "<":
				return "(" + col + " < ?)", []any{f(day(p))}, nil
			default:
				return "(" + col + " < ?)", []any{f(day(p).AddDate(0, 0, 1))}, nil
			}
		}
	}
	if d, ok := parseRel(v); ok {
		return "(" + col + " >= ?)", []any{f(now.Add(-d))}, nil
	}
	p, err := parsePoint(v, now)
	if err != nil {
		return "", nil, err
	}
	return "(" + col + " >= ? AND " + col + " < ?)", []any{f(day(p)), f(day(p).AddDate(0, 0, 1))}, nil
}

func parseRel(s string) (time.Duration, bool) {
	m := relPattern.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	n, _ := strconv.Atoi(m[1])
	unit := map[string]time.Duration{"h": time.Hour, "d": 24 * time.Hour, "w": 7 * 24 * time.Hour, "m": 30 * 24 * time.Hour}[m[2]]
	return time.Duration(n) * unit, true
}

func parsePoint(s string, now time.Time) (time.Time, error) {
	switch s {
	case "today":
		return now, nil
	case "yesterday":
		return now.AddDate(0, 0, -1), nil
	}
	t, err := time.ParseInLocation("2006-01-02", s, now.Location())
	if err != nil {
		return time.Time{}, errors.New("want today, yesterday, 7d or YYYY-MM-DD")
	}
	return t, nil
}
