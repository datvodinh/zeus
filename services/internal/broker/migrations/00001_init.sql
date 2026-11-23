-- +goose Up
-- One workspace per broker for now; the member field stays so teams can come later.

CREATE TABLE users (
  id          text PRIMARY KEY,
  name        text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE passkeys (
  id          bytea PRIMARY KEY,
  user_id     text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  credential  jsonb NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE recovery_codes (
  user_id     text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  code_hash   bytea NOT NULL,
  used_at     timestamptz,
  PRIMARY KEY (user_id, code_hash)
);

CREATE TABLE web_sessions (
  token_hash  bytea PRIMARY KEY,
  user_id     text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at  timestamptz NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE projects (
  id            text PRIMARY KEY,
  name          text NOT NULL,
  instructions  text NOT NULL DEFAULT '',
  memory        jsonb NOT NULL DEFAULT '{}',
  created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE machines (
  id          text PRIMARY KEY,
  name        text NOT NULL,
  role        text NOT NULL,
  env         text NOT NULL,
  os          text NOT NULL DEFAULT '',
  arch        text NOT NULL DEFAULT '',
  facts       jsonb NOT NULL DEFAULT '{}',
  public_key  bytea NOT NULL,
  status      text NOT NULL DEFAULT 'pending',
  last_seen   timestamptz,
  version     text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX machines_public_key ON machines(public_key);

CREATE TABLE setup_codes (
  code_hash   bytea PRIMARY KEY,
  name        text NOT NULL,
  role        text NOT NULL,
  env         text NOT NULL,
  expires_at  timestamptz NOT NULL,
  used_at     timestamptz,
  machine_id  text
);

CREATE TABLE threads (
  id              text PRIMARY KEY,
  project_id      text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  parent_id       text REFERENCES threads(id),
  title           text NOT NULL,
  goal            text NOT NULL,
  state           text NOT NULL,
  reason          text NOT NULL DEFAULT '',
  fix             text NOT NULL DEFAULT '',
  latest          text NOT NULL DEFAULT '',
  needs           jsonb NOT NULL DEFAULT '{}',
  harness         text NOT NULL DEFAULT '',
  provider        text NOT NULL DEFAULT '',
  model           text NOT NULL DEFAULT '',
  schedule_label  text NOT NULL DEFAULT '',
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX threads_project ON threads(project_id, updated_at DESC);

CREATE TABLE runs (
  id              text PRIMARY KEY,
  thread_id       text NOT NULL REFERENCES threads(id) ON DELETE CASCADE,
  machine_id      text REFERENCES machines(id),
  state           text NOT NULL,
  harness         text NOT NULL,
  model           text NOT NULL,
  native_session  text NOT NULL DEFAULT '',
  summary         text NOT NULL DEFAULT '',
  last_dseq       bigint NOT NULL DEFAULT 0,
  started_at      timestamptz,
  ended_at        timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX runs_thread ON runs(thread_id, created_at);
CREATE INDEX runs_active ON runs(state) WHERE state IN ('queued', 'starting', 'running', 'handing_off');

-- One append-only log for every stream (chat:<project>, thread:<thread>, inbox, fleet).
CREATE TABLE stream_heads (
  stream  text PRIMARY KEY,
  seq     bigint NOT NULL
);

CREATE TABLE events (
  stream    text NOT NULL,
  seq       bigint NOT NULL,
  id        text NOT NULL,
  kind      text NOT NULL,
  ts        timestamptz NOT NULL DEFAULT now(),
  body      jsonb NOT NULL,
  PRIMARY KEY (stream, seq)
);
CREATE INDEX events_id ON events(stream, id);

CREATE TABLE approvals (
  id          text PRIMARY KEY,
  run_id      text,
  thread_id   text,
  project_id  text,
  pattern     text NOT NULL,
  body        jsonb NOT NULL,
  status      text NOT NULL DEFAULT 'pending',
  decided_by  text,
  created_at  timestamptz NOT NULL DEFAULT now(),
  expires_at  timestamptz NOT NULL,
  decided_at  timestamptz
);
CREATE INDEX approvals_pending ON approvals(status, pattern) WHERE status = 'pending';

-- Secrets are AES-GCM sealed with the broker key. Only vault reads value_sealed.
CREATE TABLE credentials (
  kind          text NOT NULL,
  name          text NOT NULL,
  env           text NOT NULL DEFAULT '',
  provider      text NOT NULL DEFAULT '',
  value_sealed  bytea NOT NULL,
  expires_at    timestamptz,
  updated_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (kind, name, env)
);

CREATE TABLE usage_meters (
  login            text PRIMARY KEY,
  provider         text NOT NULL,
  utilization      double precision NOT NULL DEFAULT 0,
  window_name      text NOT NULL DEFAULT '',
  resets_at        timestamptz,
  status           text NOT NULL DEFAULT 'allowed',
  spend_day        date,
  spend_today_usd  double precision NOT NULL DEFAULT 0,
  updated_at       timestamptz NOT NULL DEFAULT now()
);

-- Coordinator wakes: one turn per event, serialized per project.
CREATE TABLE wakes (
  id          text PRIMARY KEY,
  project_id  text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  kind        text NOT NULL,
  envelope    text NOT NULL,
  state       text NOT NULL DEFAULT 'queued',
  attempts    int NOT NULL DEFAULT 0,
  created_at  timestamptz NOT NULL DEFAULT now(),
  started_at  timestamptz,
  done_at     timestamptz
);
CREATE INDEX wakes_queue ON wakes(project_id, created_at) WHERE state IN ('queued', 'running');

CREATE TABLE coordinator_state (
  project_id      text PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
  host_index      int NOT NULL DEFAULT 0,
  host_session    text NOT NULL DEFAULT '',
  switched_until  timestamptz
);

CREATE TABLE settings (
  key    text PRIMARY KEY,
  value  jsonb NOT NULL
);

CREATE TABLE audit (
  id        bigserial PRIMARY KEY,
  ts        timestamptz NOT NULL DEFAULT now(),
  actor     text NOT NULL,
  action    text NOT NULL,
  detail    jsonb NOT NULL DEFAULT '{}'
);

-- +goose Down
DROP TABLE audit, settings, coordinator_state, wakes, usage_meters, credentials, approvals, events, stream_heads,
  runs, threads, setup_codes, machines, projects, web_sessions, recovery_codes, passkeys, users;
