package domain_test

import (
	"testing"

	"github.com/ktsu2i/fury/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetChecklistItem(t *testing.T) {
	body := "## AC\n- [ ] one\n```\n- [ ] code\n```\n* [x] two\n"
	got, err := domain.SetChecklistItem(body, 1, false)
	require.NoError(t, err, "uncheck: %q", got)
	assert.Equal(t, "## AC\n- [ ] one\n```\n- [ ] code\n```\n* [ ] two\n", got, "uncheck: %q %v", got, err)
	got, err = domain.SetChecklistItem(body, 0, true)
	require.NoError(t, err, "check: %q", got)
	assert.Equal(t, "## AC\n- [x] one\n```\n- [ ] code\n```\n* [x] two\n", got, "check: %q %v", got, err)
	_, err = domain.SetChecklistItem(body, 2, true)
	assert.Error(t, err, "out of range should fail")
}
