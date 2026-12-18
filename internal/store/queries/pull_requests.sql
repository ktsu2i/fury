-- name: UpsertPullRequest :one
INSERT INTO pull_requests (
  repository_id, number, title, url, author, head_ref, head_sha, body, state, is_draft,
  ci_state, review_decision, review_requested, mergeable, additions, deletions,
  created_at, updated_at, synced_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (repository_id, number) DO UPDATE SET
  title = excluded.title, url = excluded.url, author = excluded.author,
  head_ref = excluded.head_ref, head_sha = excluded.head_sha, body = excluded.body,
  state = excluded.state, is_draft = excluded.is_draft, ci_state = excluded.ci_state,
  review_decision = excluded.review_decision, review_requested = excluded.review_requested,
  mergeable = excluded.mergeable, additions = excluded.additions, deletions = excluded.deletions,
  created_at = excluded.created_at, updated_at = excluded.updated_at, synced_at = excluded.synced_at
RETURNING *;

-- name: GetPullRequestByNumber :one
SELECT * FROM pull_requests WHERE repository_id = ? AND number = ?;

-- name: LinkTaskPullRequest :exec
INSERT INTO task_pull_requests (task_id, pr_id, linked_by) VALUES (?, ?, ?)
ON CONFLICT (task_id, pr_id) DO NOTHING;

-- name: UnlinkTaskPullRequest :exec
DELETE FROM task_pull_requests WHERE task_id = ? AND pr_id = ?;

-- name: ListTasksForPullRequest :many
SELECT t.* FROM tasks t JOIN task_pull_requests tp ON tp.task_id = t.id WHERE tp.pr_id = ?;

-- name: ListPullRequestsForTask :many
SELECT pr.* FROM pull_requests pr JOIN task_pull_requests tp ON tp.pr_id = pr.id WHERE tp.task_id = ?
ORDER BY pr.number;
