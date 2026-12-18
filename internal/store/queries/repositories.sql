-- name: UpsertRepository :one
INSERT INTO repositories (remote_url, owner, name, path, created_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (remote_url) DO UPDATE SET
  owner = excluded.owner,
  name  = excluded.name,
  path  = CASE WHEN excluded.path = '' THEN repositories.path ELSE excluded.path END
RETURNING *;

-- name: GetRepository :one
SELECT * FROM repositories WHERE id = ?;

-- name: GetRepositoryByName :one
SELECT * FROM repositories WHERE owner = ? AND name = ?;

-- name: ListRepositories :many
SELECT * FROM repositories ORDER BY owner, name;

-- name: SetRepositoryPRSyncedAt :exec
UPDATE repositories SET pr_synced_at = ? WHERE id = ?;

-- name: DeletePriorities :exec
DELETE FROM priorities WHERE repository_id = ?;

-- name: InsertPriority :exec
INSERT INTO priorities (repository_id, value, position) VALUES (?, ?, ?);

-- name: ListPriorities :many
SELECT * FROM priorities ORDER BY repository_id, position;
