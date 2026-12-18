package domain

import (
	"fmt"
	"regexp"
	"strings"
)

var checkItem = regexp.MustCompile(`^(\s*[-*+]\s+\[)([ xX])(\]\s)`)

// SetChecklistItem checks or unchecks the n-th (0-based) task list item
// ("- [ ] …") of a Markdown body, skipping fenced code blocks.
func SetChecklistItem(body string, index int, checked bool) (string, error) {
	lines := strings.Split(body, "\n")
	n := 0
	fence := false
	for i, l := range lines {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = !fence
			continue
		}
		if fence || !checkItem.MatchString(l) {
			continue
		}
		if n == index {
			mark := " "
			if checked {
				mark = "x"
			}
			lines[i] = checkItem.ReplaceAllString(l, "${1}"+mark+"${3}")
			return strings.Join(lines, "\n"), nil
		}
		n++
	}
	return "", fmt.Errorf("checklist item %d not found", index)
}
