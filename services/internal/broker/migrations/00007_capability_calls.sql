-- +goose Up
-- Each call a capability node answered, for its Recent calls; the audit log keeps the full record.
CREATE TABLE capability_calls (
  id          text PRIMARY KEY,
  machine_id  text NOT NULL REFERENCES machines(id) ON DELETE CASCADE,
  thread_id   text REFERENCES threads(id) ON DELETE SET NULL,
  command     text NOT NULL,
  call        text NOT NULL,
  write       boolean NOT NULL DEFAULT false,
  status      text NOT NULL,
  rows        integer NOT NULL DEFAULT 0,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX capability_calls_machine ON capability_calls(machine_id, created_at DESC);
CREATE INDEX capability_calls_thread ON capability_calls(thread_id, created_at DESC);

-- +goose Down
DROP TABLE capability_calls;
