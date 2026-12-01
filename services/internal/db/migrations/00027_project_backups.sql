-- +goose Up
-- The newest backup the broker keeps of each project (ADR 0007): sealed for the key your recovery phrase makes, so
-- the broker has its size and age and cannot open it. key_id is the start of the hash of the key it is sealed for.
CREATE TABLE project_backups (
  project_id text PRIMARY KEY,
  machine_id text NOT NULL,
  mark text NOT NULL,
  key_id text NOT NULL,
  bytes bigint NOT NULL,
  made_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE project_backups;
