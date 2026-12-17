-- +goose Up
-- A row of a page's data (its bridge.rows): a key and a JSON value that the page, the people using it and the thread
-- that made it read and write, kept with the artifact and gone with it. rows_at is the time of an artifact's rows'
-- last change, so an open page reads them again.
CREATE TABLE artifact_rows (
  project_id text NOT NULL,
  name       text NOT NULL,
  key        text NOT NULL,
  value      jsonb NOT NULL,
  by_name    text NOT NULL DEFAULT '',
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (project_id, name, key),
  FOREIGN KEY (project_id, name) REFERENCES artifacts (project_id, name) ON DELETE CASCADE
);

ALTER TABLE artifacts ADD COLUMN rows_at timestamptz;

-- +goose Down
ALTER TABLE artifacts DROP COLUMN rows_at;
DROP TABLE artifact_rows;
