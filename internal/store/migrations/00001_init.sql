-- +goose Up
CREATE TABLE repositories (
  id            INTEGER PRIMARY KEY,
  remote_url    TEXT NOT NULL UNIQUE,      -- normalized git remote (github.com/owner/name)
  owner         TEXT NOT NULL,
  name          TEXT NOT NULL,
  path          TEXT NOT NULL DEFAULT '',  -- last local path seen (to read fury.yaml)
  pr_synced_at  TEXT,
  created_at    TEXT NOT NULL
);

CREATE TABLE tasks (
  id            INTEGER PRIMARY KEY,       -- the 142 of TASK-142
  repository_id INTEGER NOT NULL REFERENCES repositories(id),
  title         TEXT NOT NULL,
  body          TEXT NOT NULL DEFAULT '',  -- free-form Markdown
  status        TEXT NOT NULL DEFAULT 'inbox'
                CHECK (status IN ('inbox','todo','in_progress','in_review','done','dismissed')),
  priority      TEXT NOT NULL,             -- a value from fury.yaml
  seen_at       TEXT,
  created_at    TEXT NOT NULL,
  updated_at    TEXT NOT NULL
);
CREATE INDEX tasks_status ON tasks (repository_id, status, created_at);

CREATE TABLE task_notes (
  id         INTEGER PRIMARY KEY,
  task_id    INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  body       TEXT NOT NULL,
  author     TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE INDEX task_notes_task ON task_notes (task_id, created_at);

CREATE TABLE task_labels (
  task_id    INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  group_name TEXT NOT NULL,                -- type
  value      TEXT NOT NULL,                -- bug
  PRIMARY KEY (task_id, group_name, value)
);
CREATE INDEX task_labels_value ON task_labels (group_name, value);

-- A copy of priorities.values from fury.yaml, used for ordering.
CREATE TABLE priorities (
  repository_id INTEGER NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
  value         TEXT NOT NULL,
  position      INTEGER NOT NULL,
  PRIMARY KEY (repository_id, value)
);

CREATE TABLE runs (
  id               INTEGER PRIMARY KEY,
  task_id          INTEGER NOT NULL REFERENCES tasks(id),
  agent            TEXT NOT NULL,          -- claude, codex …
  branch           TEXT NOT NULL,          -- fury/TASK-142-…
  session_url      TEXT,
  state            TEXT NOT NULL CHECK (state IN ('running','finished','released')),
  lease_expires_at TEXT NOT NULL,
  started_at       TEXT NOT NULL,
  ended_at         TEXT
);
CREATE UNIQUE INDEX runs_one_active ON runs (task_id) WHERE state = 'running';

CREATE TABLE pull_requests (
  id              INTEGER PRIMARY KEY,
  repository_id   INTEGER NOT NULL REFERENCES repositories(id),
  number          INTEGER NOT NULL,
  title           TEXT NOT NULL,
  url             TEXT NOT NULL,
  author          TEXT NOT NULL DEFAULT '',
  head_ref        TEXT NOT NULL,
  head_sha        TEXT NOT NULL,
  body            TEXT NOT NULL DEFAULT '',
  state           TEXT NOT NULL,           -- open / closed / merged
  is_draft        INTEGER NOT NULL,
  ci_state        TEXT NOT NULL,           -- pending / success / failure / none
  review_decision TEXT,                    -- approved / changes_requested / review_required
  review_requested INTEGER NOT NULL DEFAULT 0, -- the viewer is a requested reviewer
  mergeable       TEXT NOT NULL,           -- mergeable / conflicting / unknown
  additions       INTEGER NOT NULL DEFAULT 0,
  deletions       INTEGER NOT NULL DEFAULT 0,
  created_at      TEXT NOT NULL,           -- created on GitHub
  updated_at      TEXT NOT NULL,           -- updated on GitHub
  synced_at       TEXT NOT NULL,
  UNIQUE (repository_id, number)
);

CREATE TABLE task_pull_requests (
  task_id   INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  pr_id     INTEGER NOT NULL REFERENCES pull_requests(id) ON DELETE CASCADE,
  linked_by TEXT NOT NULL CHECK (linked_by IN ('branch','trailer','manual')),
  PRIMARY KEY (task_id, pr_id)
);
CREATE INDEX task_pull_requests_pr ON task_pull_requests (pr_id);

-- Operation history for Undo
CREATE TABLE events (
  id         INTEGER PRIMARY KEY,
  task_id    INTEGER REFERENCES tasks(id) ON DELETE CASCADE,
  kind       TEXT NOT NULL,                -- approve / dismiss / priority / label / seen …
  payload    TEXT NOT NULL DEFAULT '{}',   -- previous values for Undo (JSON)
  actor      TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  undone_at  TEXT
);
CREATE INDEX events_created ON events (created_at);

-- rowid = tasks.id
CREATE VIRTUAL TABLE task_search USING fts5(
  title, body, notes, tokenize = 'trigram'
);

-- +goose Down
DROP TABLE task_search;
DROP TABLE events;
DROP TABLE task_pull_requests;
DROP TABLE pull_requests;
DROP TABLE runs;
DROP TABLE priorities;
DROP TABLE task_labels;
DROP TABLE task_notes;
DROP TABLE tasks;
DROP TABLE repositories;
