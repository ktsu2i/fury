-- name: CreateRun :one
INSERT INTO runs (task_id, agent, branch, session_url, state, lease_expires_at, started_at)
VALUES (?, ?, ?, ?, 'running', ?, ?)
RETURNING *;

-- name: GetRun :one
SELECT * FROM runs WHERE id = ?;

-- name: GetActiveRunForTask :one
SELECT * FROM runs WHERE task_id = ? AND state = 'running';

-- name: UpdateRunSession :one
UPDATE runs SET session_url = ? WHERE id = ?
RETURNING *;

-- name: ExtendRunLease :one
UPDATE runs SET lease_expires_at = ? WHERE id = ?
RETURNING *;

-- name: EndRun :one
UPDATE runs SET state = ?, ended_at = ? WHERE id = ? AND state = 'running'
RETURNING *;
