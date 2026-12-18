package domain_test

import (
	"testing"

	"github.com/ktsu2i/fury/internal/domain"

	"github.com/stretchr/testify/assert"
)

func TestTransition(t *testing.T) {
	ok := []struct {
		from, to domain.Status
		by       domain.Trigger
	}{
		{domain.StatusInbox, domain.StatusTodo, domain.TriggerApprove},
		{domain.StatusDismissed, domain.StatusTodo, domain.TriggerApprove},
		{domain.StatusInbox, domain.StatusDismissed, domain.TriggerDismiss},
		{domain.StatusTodo, domain.StatusDismissed, domain.TriggerDismiss},
		{domain.StatusTodo, domain.StatusInProgress, domain.TriggerClaim},
		{domain.StatusInProgress, domain.StatusInReview, domain.TriggerPROpen},
		{domain.StatusInReview, domain.StatusDone, domain.TriggerPRMerge},
		{domain.StatusInProgress, domain.StatusTodo, domain.TriggerRequeue},
	}
	for _, c := range ok {
		assert.NoError(t, domain.Transition(c.from, c.to, c.by), "%s %s→%s", c.by, c.from, c.to)
	}
	bad := []struct {
		from, to domain.Status
		by       domain.Trigger
	}{
		{domain.StatusInProgress, domain.StatusTodo, domain.TriggerApprove},
		{domain.StatusDone, domain.StatusDismissed, domain.TriggerDismiss},
		{domain.StatusInbox, domain.StatusInProgress, domain.TriggerClaim},
		{domain.StatusDone, domain.StatusTodo, domain.TriggerRequeue},
	}
	for _, c := range bad {
		err := domain.Transition(c.from, c.to, c.by)
		assert.Error(t, err, "%s %s→%s should fail", c.by, c.from, c.to)
	}
}
