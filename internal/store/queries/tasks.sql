-- name: CreateTask :one
INSERT INTO tasks (repository_id, title, body, status, priority, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetTask :one
SELECT * FROM tasks WHERE id = ?;

-- name: UpdateTaskContent :one
UPDATE tasks SET title = ?, body = ?, updated_at = ? WHERE id = ?
RETURNING *;

-- name: UpdateTaskStatus :one
UPDATE tasks SET status = ?, updated_at = ? WHERE id = ?
RETURNING *;

-- name: UpdateTaskPriority :one
UPDATE tasks SET priority = ?, updated_at = ? WHERE id = ?
RETURNING *;

-- name: SetTaskSeen :exec
UPDATE tasks SET seen_at = ? WHERE id = ?;

-- name: TouchTask :exec
UPDATE tasks SET updated_at = ? WHERE id = ?;

-- name: ListTaskNotes :many
SELECT * FROM task_notes WHERE task_id = ? ORDER BY created_at, id;

-- name: CreateTaskNote :one
INSERT INTO task_notes (task_id, body, author, created_at) VALUES (?, ?, ?, ?)
RETURNING *;

-- name: ListTaskLabels :many
SELECT * FROM task_labels WHERE task_id = ? ORDER BY group_name, value;

-- name: AddTaskLabel :exec
INSERT OR IGNORE INTO task_labels (task_id, group_name, value) VALUES (?, ?, ?);

-- name: RemoveTaskLabel :exec
DELETE FROM task_labels WHERE task_id = ? AND group_name = ? AND value = ?;

-- name: RemoveTaskLabelGroup :exec
DELETE FROM task_labels WHERE task_id = ? AND group_name = ?;

-- name: InsertEvent :one
INSERT INTO events (task_id, kind, payload, actor, created_at, batch) VALUES (?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: LastUndoableEvent :one
SELECT * FROM events
WHERE actor = ? AND undone_at IS NULL AND (kind LIKE 'status:%' OR kind = 'meta')
  AND kind NOT IN ('status:claim', 'status:release', 'status:pr_open', 'status:merged', 'status:pr_closed')
ORDER BY id DESC LIMIT 1;

-- name: EventsInBatch :many
SELECT * FROM events WHERE batch = ? AND actor = ? AND undone_at IS NULL ORDER BY id DESC;

-- name: MarkEventUndone :exec
UPDATE events SET undone_at = ? WHERE id = ?;

-- name: DeleteTaskNote :exec
DELETE FROM task_notes WHERE id = ?;
