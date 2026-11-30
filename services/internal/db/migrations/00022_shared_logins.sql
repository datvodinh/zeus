-- +goose Up
-- A harness subscription sign-in is kept on one of your own computers, never here (ADR 0007). The broker records
-- only which computer keeps it and what that computer read from it: who is signed in, the plan, until when.
CREATE TABLE shared_logins (
  harness text PRIMARY KEY,
  machine_id text NOT NULL,
  account text NOT NULL DEFAULT '',
  plan text NOT NULL DEFAULT '',
  expires_at timestamptz,
  renewed_at timestamptz NOT NULL DEFAULT now(),
  -- ok, or expired once the vendor refused a renewal or the computer that kept it is gone
  state text NOT NULL DEFAULT 'ok',
  hint text NOT NULL DEFAULT '',
  -- a login file a CLI renewed on another computer while this one was off, sealed for this one; passed on when it is back
  pending bytea
);

-- The sign-ins the broker stored before are deleted: sign in again and the computer keeps it.
DELETE FROM leases WHERE kind IN ('agent_login', 'claude_token');
DELETE FROM credentials WHERE kind IN ('agent_login', 'claude_token');

-- +goose Down
DROP TABLE shared_logins;
