-- +goose Up
-- What the app screens need beyond P1's core: project scope, credential scope and leases, schedules.

ALTER TABLE projects
  ADD COLUMN repos     text[] NOT NULL DEFAULT '{}',
  ADD COLUMN machines  text[] NOT NULL DEFAULT '{}',
  ADD COLUMN env       text NOT NULL DEFAULT 'dev';

-- Agents you allowed on a machine (harness names); empty = every harness it has.
ALTER TABLE machines ADD COLUMN allowed text[] NOT NULL DEFAULT '{}';

ALTER TABLE credentials
  ADD COLUMN machines       text[] NOT NULL DEFAULT '{}',
  ADD COLUMN agents         text[] NOT NULL DEFAULT '{}',
  ADD COLUMN lease_s        int NOT NULL DEFAULT 3600,
  ADD COLUMN ask_each_time  boolean NOT NULL DEFAULT false,
  ADD COLUMN hint           text NOT NULL DEFAULT '';

-- One row per credential handed to a run. Revoking ends the lease; the daemon drops it at its next check.
CREATE TABLE leases (
  id          text PRIMARY KEY,
  kind        text NOT NULL,
  name        text NOT NULL,
  env         text NOT NULL,
  run_id      text NOT NULL,
  machine_id  text,
  harness     text NOT NULL DEFAULT '',
  issued_at   timestamptz NOT NULL DEFAULT now(),
  expires_at  timestamptz NOT NULL,
  revoked_at  timestamptz
);
CREATE INDEX leases_live ON leases(kind, name, env) WHERE revoked_at IS NULL;

CREATE TABLE schedules (
  id           text PRIMARY KEY,
  project_id   text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  body         jsonb NOT NULL,
  state        text NOT NULL,
  next_run_at  timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX schedules_due ON schedules(next_run_at) WHERE state = 'active';

CREATE TABLE schedule_runs (
  id           text PRIMARY KEY,
  schedule_id  text NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
  for_at       timestamptz NOT NULL,
  state        text NOT NULL,
  attempt      int NOT NULL DEFAULT 1,
  machine_id   text,
  thread_id    text,
  exit_code    int NOT NULL DEFAULT 0,
  log          text NOT NULL DEFAULT '',
  started_at   timestamptz,
  ended_at     timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now(),
  UNIQUE (schedule_id, for_at, attempt)
);
CREATE INDEX schedule_runs_by ON schedule_runs(schedule_id, created_at DESC);

-- Sign-in methods from the boards: email code, GitHub, Apple. A passkey is the second factor once added.
ALTER TABLE users
  ADD COLUMN email      text UNIQUE,
  ADD COLUMN github_id  text UNIQUE,
  ADD COLUMN github_login text NOT NULL DEFAULT '',
  ADD COLUMN apple_sub  text UNIQUE;

ALTER TABLE web_sessions
  ADD COLUMN mfa_ok     boolean NOT NULL DEFAULT true,
  ADD COLUMN stepup_at  timestamptz;

CREATE TABLE email_codes (
  email       text PRIMARY KEY,
  code_hash   bytea NOT NULL,
  attempts    int NOT NULL DEFAULT 0,
  expires_at  timestamptz NOT NULL
);

-- +goose Down
DROP TABLE email_codes;
ALTER TABLE web_sessions DROP COLUMN mfa_ok, DROP COLUMN stepup_at;
ALTER TABLE users DROP COLUMN email, DROP COLUMN github_id, DROP COLUMN github_login, DROP COLUMN apple_sub;
DROP TABLE schedule_runs, schedules, leases;
ALTER TABLE credentials DROP COLUMN machines, DROP COLUMN agents, DROP COLUMN lease_s, DROP COLUMN ask_each_time, DROP COLUMN hint;
ALTER TABLE machines DROP COLUMN allowed;
ALTER TABLE projects DROP COLUMN repos, DROP COLUMN machines, DROP COLUMN env;
