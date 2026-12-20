package query

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

type Term struct {
	Neg    bool
	Key    string   // "" for free text
	Values []string // comma-separated alternatives (ORed)
	Text   string   // free text
}

type Query struct {
	Terms []Term
}

var fieldKeys = []string{"status", "priority", "repo", "is", "id", "sort", "created", "updated"}

// A label group with one of these names could never be searched, since the
// field takes the key.
func IsFieldKey(name string) bool {
	return slices.Contains(fieldKeys, name)
}

var isValues = map[string]bool{
	"open": true, "closed": true,
}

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
				for part := range strings.SplitSeq(v, ",") {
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
				return fmt.Errorf("is:%s is unknown (want open or closed)", v)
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

func (q *Query) Sort() string {
	for _, t := range q.Terms {
		if t.Key == "sort" {
			return t.Values[0]
		}
	}
	return ""
}

func (q *Query) HasKey(key string) bool {
	for _, t := range q.Terms {
		if t.Key == key {
			return true
		}
	}
	return false
}

func (q *Query) FiltersStatus() bool {
	for _, t := range q.Terms {
		// -status:inbox narrows the open tasks; it does not ask for closed ones.
		// -is:open does, so is: counts either way.
		if t.Key == "is" || !t.Neg && (t.Key == "status" || t.Key == "id") {
			return true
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
