package domain

import (
	"fmt"
	"regexp"
	"strings"
)

var checkItem = regexp.MustCompile(`^((?:\s*>)*\s*(?:[-*+]|\d{1,9}[.)])\s+\[)([ xX])(\]\s)`)

// The Web UI names the item by its source line, not by its position among the
// items, because only a Markdown parser can tell which lines are checklist
// items (code blocks, block quotes, ordered lists); this only checks that the
// line still looks like one.
func SetChecklistItem(body string, line int, checked bool) (string, error) {
	lines := strings.Split(body, "\n")
	if line < 1 || line > len(lines) || !checkItem.MatchString(lines[line-1]) {
		return "", fmt.Errorf("line %d is not a checklist item", line)
	}
	mark := " "
	if checked {
		mark = "x"
	}
	lines[line-1] = checkItem.ReplaceAllString(lines[line-1], "${1}"+mark+"${3}")
	return strings.Join(lines, "\n"), nil
}
