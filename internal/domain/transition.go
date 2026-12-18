package domain

import "fmt"

// Trigger says why a status changes. People only triage; the rest is driven
// by fury itself (claim, PR detection, merge).
type Trigger string

const (
	TriggerApprove Trigger = "approve" // person: inbox/dismissed → todo
	TriggerDismiss Trigger = "dismiss" // person: inbox/todo → dismissed
	TriggerRequeue Trigger = "requeue" // person: stalled in_progress, or dismissed → todo/inbox
	TriggerUndo    Trigger = "undo"    // person: revert a triage action
	TriggerClaim   Trigger = "claim"   // agent: todo → in_progress
	TriggerRelease Trigger = "release" // agent: in_progress → todo
	TriggerPROpen  Trigger = "pr_open" // sync: in_progress/todo → in_review
	TriggerPRMerge Trigger = "merged"  // sync: in_review/in_progress/todo → done
	TriggerPRClose Trigger = "pr_closed"
)

var transitions = map[Trigger]map[Status][]Status{
	TriggerApprove: {StatusInbox: {StatusTodo}, StatusDismissed: {StatusTodo}},
	TriggerDismiss: {StatusInbox: {StatusDismissed}, StatusTodo: {StatusDismissed}},
	TriggerRequeue: {StatusInProgress: {StatusTodo}, StatusDismissed: {StatusTodo, StatusInbox}, StatusInReview: {StatusTodo}},
	TriggerUndo: {
		StatusTodo:      {StatusInbox, StatusDismissed},
		StatusDismissed: {StatusInbox, StatusTodo},
		StatusInbox:     {StatusTodo, StatusDismissed},
	},
	TriggerClaim:   {StatusTodo: {StatusInProgress}},
	TriggerRelease: {StatusInProgress: {StatusTodo}},
	TriggerPROpen:  {StatusTodo: {StatusInReview}, StatusInProgress: {StatusInReview}},
	TriggerPRMerge: {StatusTodo: {StatusDone}, StatusInProgress: {StatusDone}, StatusInReview: {StatusDone}},
	// A closed (unmerged) PR sends the task back to the queue.
	TriggerPRClose: {StatusInReview: {StatusTodo}},
}

// Transition checks that trigger may move a task from one status to another.
func Transition(from, to Status, by Trigger) error {
	for _, allowed := range transitions[by][from] {
		if allowed == to {
			return nil
		}
	}
	return fmt.Errorf("cannot %s a task that is %s", by, from.Display())
}
