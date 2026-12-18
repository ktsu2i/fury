-- +goose Up
-- Settings shared by every repository, such as the directory of fury.yaml.
CREATE TABLE settings (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

-- +goose Down
DROP TABLE settings;
