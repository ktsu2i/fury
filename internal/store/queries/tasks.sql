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
INSERT INTO events (task_id, kind, payload, actor, created_at) VALUES (?, ?, ?, ?, ?)
RETURNING id;
