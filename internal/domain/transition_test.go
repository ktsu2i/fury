package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTransition(t *testing.T) {
	ok := []struct {
		from, to Status
		by       Trigger
	}{
		{StatusInbox, StatusTodo, TriggerApprove},
		{StatusDismissed, StatusTodo, TriggerApprove},
		{StatusInbox, StatusDismissed, TriggerDismiss},
		{StatusTodo, StatusDismissed, TriggerDismiss},
		{StatusTodo, StatusInProgress, TriggerClaim},
		{StatusInProgress, StatusInReview, TriggerPROpen},
		{StatusInReview, StatusDone, TriggerPRMerge},
		{StatusInProgress, StatusTodo, TriggerRequeue},
	}
	for _, c := range ok {
		assert.NoError(t, Transition(c.from, c.to, c.by), "%s %s→%s", c.by, c.from, c.to)
	}
	bad := []struct {
		from, to Status
		by       Trigger
	}{
		{StatusInProgress, StatusTodo, TriggerApprove},
		{StatusDone, StatusDismissed, TriggerDismiss},
		{StatusInbox, StatusInProgress, TriggerClaim},
		{StatusDone, StatusTodo, TriggerRequeue},
	}
	for _, c := range bad {
		err := Transition(c.from, c.to, c.by)
		assert.Error(t, err, "%s %s→%s should fail", c.by, c.from, c.to)
	}
}
