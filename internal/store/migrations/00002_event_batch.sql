-- +goose Up
-- Events written in one transaction share a batch, so Undo reverts a whole
-- multi-task triage at once.
ALTER TABLE events ADD COLUMN batch TEXT NOT NULL DEFAULT '';
CREATE INDEX events_actor ON events (actor, undone_at, id);

-- +goose Down
DROP INDEX events_actor;
ALTER TABLE events DROP COLUMN batch;
