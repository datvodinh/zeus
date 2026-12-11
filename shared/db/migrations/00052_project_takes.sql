-- +goose Up
-- A project this computer took over from its copy (copy.take): where the copy ended, so the records the computer it
-- was taken from wrote after it can be told apart when that computer is back. heads holds each stream's head and a
-- hash of every other row in the copy. reported_thread is the thread those late records became, once they arrived.
CREATE TABLE project_takes (
  project_id      text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  from_machine    text NOT NULL,
  taken_at        timestamptz NOT NULL DEFAULT now(),
  heads           jsonb NOT NULL,
  reported_thread text NOT NULL DEFAULT '',
  PRIMARY KEY (project_id, from_machine, taken_at)
);

-- +goose Down
DROP TABLE project_takes;
