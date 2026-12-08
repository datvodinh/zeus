-- +goose Up
-- The broker stores no model credential of any kind (2026-12-06): no shared sign-in, no pasted Claude token, no
-- model API key. An agent runs on what its own computer is signed in with, or on a provider key in that computer's
-- daemon environment. Drop the record of who kept each shared sign-in, every stored model key and token, and the
-- leases that named them.
DROP TABLE IF EXISTS shared_logins;
DELETE FROM leases WHERE kind IN ('api_key', 'claude_token', 'agent_login');
DELETE FROM credentials WHERE kind IN ('api_key', 'claude_token', 'agent_login');

-- +goose Down
CREATE TABLE shared_logins (
  harness text PRIMARY KEY,
  machine_id text NOT NULL,
  account text NOT NULL DEFAULT '',
  plan text NOT NULL DEFAULT '',
  expires_at timestamptz,
  renewed_at timestamptz NOT NULL DEFAULT now(),
  state text NOT NULL DEFAULT 'ok',
  hint text NOT NULL DEFAULT '',
  pending bytea
);
