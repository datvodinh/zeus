-- +goose Up
-- A thread's work at a turn end (git bundle or files), sealed in the blob store, so a move carries it.
CREATE TABLE checkpoints (
  id          text PRIMARY KEY,
  thread_id   text NOT NULL REFERENCES threads(id) ON DELETE CASCADE,
  run_id      text NOT NULL,
  machine_id  text,
  size        bigint NOT NULL DEFAULT 0,
  meta        jsonb NOT NULL DEFAULT '{}',
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX checkpoints_thread ON checkpoints (thread_id, created_at DESC);

-- +goose Down
DROP TABLE checkpoints;
