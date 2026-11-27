-- +goose Up
-- Questions for you from agents, the coordinator and policy (contract 16): one item on chat, thread and Inbox.
CREATE TABLE questions (
  id          text PRIMARY KEY,
  project_id  text NOT NULL,
  thread_id   text,
  run_id      text,
  -- agent | coordinator | policy
  source      text NOT NULL,
  -- A policy confirmation answers this approval.
  approval_id text,
  body        jsonb NOT NULL,
  state       text NOT NULL DEFAULT 'open',
  created_at  timestamptz NOT NULL DEFAULT now(),
  answered_at timestamptz
);
CREATE INDEX questions_open ON questions(state, thread_id) WHERE state = 'open';

-- +goose Down
DROP TABLE questions;
