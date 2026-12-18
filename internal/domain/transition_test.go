package domain

import "testing"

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
		if err := Transition(c.from, c.to, c.by); err != nil {
			t.Errorf("%s %s→%s: %v", c.by, c.from, c.to, err)
		}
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
		if err := Transition(c.from, c.to, c.by); err == nil {
			t.Errorf("%s %s→%s should fail", c.by, c.from, c.to)
		}
	}
}
