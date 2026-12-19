package query

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ktsu2i/fury/internal/domain"
)

type Predicate func(domain.Task) bool

func (q *Query) Compile(now time.Time, anyWord bool) (Predicate, error) {
	var filters, words []Predicate
	if !q.FiltersStatus() {
		filters = append(filters, func(t domain.Task) bool { return !t.Closed() })
	}
	for _, term := range q.Terms {
		if term.Key == "sort" {
			continue
		}
		var alternatives []Predicate
		if term.Key == "" {
			word := strings.ToLower(term.Text)
			// A word that is a task number (TASK-142, task-142, 142) also
			// finds that task by its ID.
			id := ""
			if n, err := domain.ParseTaskID(term.Text); err == nil {
				id = domain.FormatTaskID(n)
			}
			match := func(t domain.Task) bool {
				return t.ID == id || strings.Contains(strings.ToLower(t.Title+"\n"+t.Body+"\n"+t.Notes), word)
			}
			if anyWord && !term.Neg {
				words = append(words, match)
				continue
			}
			alternatives = append(alternatives, match)
		}
		for _, v := range term.Values {
			pred, err := condition(term.Key, v, now)
			if err != nil {
				return nil, err
			}
			alternatives = append(alternatives, pred)
		}
		filters = append(filters, func(t domain.Task) bool {
			return slices.ContainsFunc(alternatives, func(p Predicate) bool { return p(t) }) != term.Neg
		})
	}
	return func(t domain.Task) bool {
		for _, f := range filters {
			if !f(t) {
				return false
			}
		}
		return len(words) == 0 || slices.ContainsFunc(words, func(p Predicate) bool { return p(t) })
	}, nil
}

func condition(key, v string, now time.Time) (Predicate, error) {
	switch key {
	case "status":
		st, err := domain.ParseStatus(v)
		return func(t domain.Task) bool { return t.Status == string(st) }, err
	case "is":
		return func(t domain.Task) bool { return t.Closed() == strings.EqualFold(v, "closed") }, nil
	case "id":
		id, err := domain.ParseTaskID(v)
		return func(t domain.Task) bool { return t.ID == domain.FormatTaskID(id) }, err
	case "repo":
		return func(t domain.Task) bool {
			return strings.EqualFold(t.Repository, v) || strings.HasSuffix(strings.ToLower(t.Repository), "/"+strings.ToLower(v))
		}, nil
	case "priority":
		return func(t domain.Task) bool { return t.Priority == v }, nil
	case "created", "updated":
		from, to, err := dateRange(v, now)
		return func(t domain.Task) bool {
			s := t.CreatedAt
			if key == "updated" {
				s = t.UpdatedAt
			}
			d := domain.ParseTime(s)
			return !d.Before(from) && (to.IsZero() || d.Before(to))
		}, err
	default:
		return func(t domain.Task) bool { return slices.Contains(t.Labels, key+":"+v) }, nil
	}
}

var relPattern = regexp.MustCompile(`^(\d+)([hdwm])$`)

// Bounds are inclusive at the start and exclusive at the end.
// Relative comparisons use age, so <3d selects newer tasks.
func dateRange(v string, now time.Time) (time.Time, time.Time, error) {
	var zero time.Time
	day := func(d time.Time) time.Time { return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location()) }
	if a, b, ok := strings.Cut(v, ".."); ok {
		start, err := parsePoint(a, now)
		if err != nil {
			return zero, zero, err
		}
		end, err := parsePoint(b, now)
		return day(start), day(end).AddDate(0, 0, 1), err
	}
	value := strings.TrimLeft(v, "<>=")
	op := strings.TrimSuffix(v, value)
	if d, ok := parseRel(value); ok {
		if strings.HasPrefix(op, ">") {
			return zero, now.Add(-d), nil
		}
		return now.Add(-d), zero, nil
	}
	p, err := parsePoint(value, now)
	start := day(p)
	end := start.AddDate(0, 0, 1)
	switch op {
	case ">":
		return end, zero, err
	case ">=":
		return start, zero, err
	case "<":
		return zero, start, err
	case "<=":
		return zero, end, err
	case "":
		return start, end, err
	default:
		return zero, zero, errors.New("invalid date comparison")
	}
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
