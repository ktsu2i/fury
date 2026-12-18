// Package domain holds fury's core types and rules. It does no I/O.
package domain

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Status is a task's lifecycle state.
type Status string

const (
	StatusInbox      Status = "inbox"
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in_progress"
	StatusInReview   Status = "in_review"
	StatusDone       Status = "done"
	StatusDismissed  Status = "dismissed"
)

// Statuses lists every status in lifecycle order.
var Statuses = []Status{StatusInbox, StatusTodo, StatusInProgress, StatusInReview, StatusDone, StatusDismissed}

// ParseStatus accepts both in_progress and in-progress spellings.
func ParseStatus(s string) (Status, error) {
	n := Status(strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), "-", "_"))
	for _, st := range Statuses {
		if st == n {
			return st, nil
		}
	}
	return "", fmt.Errorf("unknown status %q (want inbox, todo, in-progress, in-review, done or dismissed)", s)
}

// Display is the hyphenated spelling shown to people.
func (s Status) Display() string { return strings.ReplaceAll(string(s), "_", "-") }

// Closed reports whether the task is finished and hidden from normal lists.
func (s Status) Closed() bool { return s == StatusDone || s == StatusDismissed }

// TaskIDPrefix is the prefix of every task id.
const TaskIDPrefix = "TASK-"

// FormatTaskID renders 142 as TASK-142.
func FormatTaskID(id int64) string { return TaskIDPrefix + strconv.FormatInt(id, 10) }

// ParseTaskID accepts TASK-142, task-142 and 142.
func ParseTaskID(s string) (int64, error) {
	t := strings.TrimSpace(s)
	if len(t) > len(TaskIDPrefix) && strings.EqualFold(t[:len(TaskIDPrefix)], TaskIDPrefix) {
		t = t[len(TaskIDPrefix):]
	}
	id, err := strconv.ParseInt(t, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid task id %q (want TASK-142 or 142)", s)
	}
	return id, nil
}

// TimeLayout is how times are stored: fixed width, UTC, so text order is time order.
const TimeLayout = "2006-01-02T15:04:05.000Z"

// FormatTime formats t for storage.
func FormatTime(t time.Time) string { return t.UTC().Format(TimeLayout) }

// ParseTime parses a stored time. Empty yields the zero time.
func ParseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(TimeLayout, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339Nano, s)
	}
	return t
}
