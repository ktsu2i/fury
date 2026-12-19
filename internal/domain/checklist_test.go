package domain_test

import (
	"fmt"
	"testing"

	"github.com/ktsu2i/fury/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetChecklistItem(t *testing.T) {
	body := "## AC\n- [ ] one\n1. [ ] two\n> - [ ] quoted\n    - [ ] code\n* [x] three\n2) [X] four\r\n"
	for _, c := range []struct {
		line    int
		checked bool
		want    string
	}{
		{2, true, "## AC\n- [x] one\n1. [ ] two\n> - [ ] quoted\n    - [ ] code\n* [x] three\n2) [X] four\r\n"},
		{3, true, "## AC\n- [ ] one\n1. [x] two\n> - [ ] quoted\n    - [ ] code\n* [x] three\n2) [X] four\r\n"},
		{4, true, "## AC\n- [ ] one\n1. [ ] two\n> - [x] quoted\n    - [ ] code\n* [x] three\n2) [X] four\r\n"},
		{6, false, "## AC\n- [ ] one\n1. [ ] two\n> - [ ] quoted\n    - [ ] code\n* [ ] three\n2) [X] four\r\n"},
		{7, false, "## AC\n- [ ] one\n1. [ ] two\n> - [ ] quoted\n    - [ ] code\n* [x] three\n2) [ ] four\r\n"},
	} {
		got, err := domain.SetChecklistItem(body, c.line, c.checked)
		require.NoError(t, err, "line %d", c.line)
		assert.Equal(t, c.want, got, "line %d", c.line)
	}
	for _, line := range []int{0, 1, 8, 9} {
		_, err := domain.SetChecklistItem(body, line, true)
		assert.EqualError(t, err, fmt.Sprintf("line %d is not a checklist item", line))
	}
}
