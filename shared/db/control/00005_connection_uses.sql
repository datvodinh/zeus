-- +goose Up
-- Where each connection is allowed (connectors P8, D25): a thread a person allowed it in, until it resolves, or a
-- schedule a person saved naming it. The project side holds the approval and reports it here, since the project may
-- be on another computer. A lease keeps its thread, so the page can say which thread a run holding it belongs to.
CREATE TABLE connection_uses (
  name         text NOT NULL,
  thread_id    text NOT NULL DEFAULT '',
  schedule_id  text NOT NULL DEFAULT '',
  project_id   text NOT NULL,
  project_name text NOT NULL DEFAULT '',
  title        text NOT NULL DEFAULT '',
  since        timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (name, thread_id, schedule_id),
  CHECK ((thread_id = '') <> (schedule_id = ''))
);
ALTER TABLE leases ADD COLUMN thread_id text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE leases DROP COLUMN thread_id;
DROP TABLE connection_uses;
