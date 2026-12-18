// Package query parses fury's search syntax and compiles it to a SQL WHERE
// clause over tasks (alias t). The CLI (-q), the Web UI query bar and the
// saved views in fury.yaml all share it.
//
// Syntax (terms are ANDed; a leading - negates a term):
//
//	repo:blog repo:ktsu2i/blog      repository by name or owner/name
//	status:inbox status:todo,in-progress
//	priority:high
//	type:bug area:auth              any other key:value is a label
//	created:today created:yesterday created:7d created:>2026-12-01
//	created:2026-12-01..2026-12-10 updated:<3d
//	is:unseen is:seen is:updated is:open is:closed is:stalled
//	id:TASK-142
//	refresh "refresh token"        free text: full-text search
package query

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// Term is one parsed term.
type Term struct {
	Neg    bool
	Key    string   // "" for free text
	Values []string // comma-separated alternatives (ORed)
	Text   string   // free text
}

// Query is a parsed query.
type Query struct {
	Terms []Term
}

var isValues = map[string]bool{
	"unseen": true, "seen": true, "updated": true, "open": true, "closed": true, "stalled": true,
}

// Parse parses a query string.
func Parse(s string) (*Query, error) {
	toks, err := tokenize(s)
	if err != nil {
		return nil, err
	}
	q := &Query{}
	var errs []error
	for _, tok := range toks {
		t := Term{}
		raw := tok.text
		if !tok.quoted && strings.HasPrefix(raw, "-") && len(raw) > 1 {
			t.Neg = true
			raw = raw[1:]
		}
		if !tok.quoted {
			if k, v, ok := strings.Cut(raw, ":"); ok && k != "" && isKey(k) {
				t.Key = strings.ToLower(k)
				if v == "" {
					errs = append(errs, fmt.Errorf("%s: value is missing", t.Key))
					continue
				}
				for _, part := range strings.Split(v, ",") {
					if part = strings.TrimSpace(part); part != "" {
						t.Values = append(t.Values, part)
					}
				}
				if tok.quotedValue != "" {
					t.Values = []string{tok.quotedValue}
				}
				if err := validate(t); err != nil {
					errs = append(errs, err)
					continue
				}
				q.Terms = append(q.Terms, t)
				continue
			}
		}
		t.Text = raw
		q.Terms = append(q.Terms, t)
	}
	return q, errors.Join(errs...)
}

func isKey(k string) bool {
	for _, r := range k {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' && r != '.' {
			return false
		}
	}
	return true
}

func validate(t Term) error {
	switch t.Key {
	case "is":
		for _, v := range t.Values {
			if !isValues[strings.ToLower(v)] {
				return fmt.Errorf("is:%s is unknown (want unseen, seen, updated, open, closed or stalled)", v)
			}
		}
	case "sort":
		if t.Neg || len(t.Values) != 1 {
			return errors.New("sort: takes one value")
		}
		switch t.Values[0] {
		case "created", "updated", "priority":
		default:
			return fmt.Errorf("sort:%s is unknown (want created, updated or priority)", t.Values[0])
		}
	}
	return nil
}

// Sort returns the sort: value, if any.
func (q *Query) Sort() string {
	for _, t := range q.Terms {
		if t.Key == "sort" {
			return t.Values[0]
		}
	}
	return ""
}

// HasKey reports whether a term uses key.
func (q *Query) HasKey(key string) bool {
	for _, t := range q.Terms {
		if t.Key == key {
			return true
		}
	}
	return false
}

// FiltersStatus reports whether the query decides which statuses are shown
// itself (status:, is:open, is:closed); otherwise lists hide closed tasks.
func (q *Query) FiltersStatus() bool {
	for _, t := range q.Terms {
		if t.Key == "status" || t.Key == "id" {
			return true
		}
		if t.Key == "is" {
			for _, v := range t.Values {
				if v == "open" || v == "closed" {
					return true
				}
			}
		}
	}
	return false
}

type token struct {
	text        string
	quoted      bool   // the whole token was "quoted"
	quotedValue string // key:"quoted value"
}

func tokenize(s string) ([]token, error) {
	var out []token
	rs := []rune(s)
	for i := 0; i < len(rs); {
		if unicode.IsSpace(rs[i]) {
			i++
			continue
		}
		if rs[i] == '"' {
			j := i + 1
			for j < len(rs) && rs[j] != '"' {
				j++
			}
			if j >= len(rs) {
				return nil, errors.New("unclosed quote")
			}
			out = append(out, token{text: string(rs[i+1 : j]), quoted: true})
			i = j + 1
			continue
		}
		j := i
		for j < len(rs) && !unicode.IsSpace(rs[j]) {
			if rs[j] == '"' {
				// key:"value with spaces"
				k := j + 1
				for k < len(rs) && rs[k] != '"' {
					k++
				}
				if k >= len(rs) {
					return nil, errors.New("unclosed quote")
				}
				prefix := string(rs[i:j])
				out = append(out, token{text: prefix + string(rs[j+1:k]), quotedValue: string(rs[j+1 : k])})
				j = k + 1
				i = j
				goto next
			}
			j++
		}
		out = append(out, token{text: string(rs[i:j])})
		i = j
	next:
	}
	return out, nil
}
