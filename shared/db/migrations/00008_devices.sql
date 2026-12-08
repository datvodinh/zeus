-- +goose Up
-- Apps that take approval pushes. A device belongs to the session that registered it: signing out removes it.
CREATE TABLE devices (
  token         text PRIMARY KEY,
  user_id       text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  session_hash  bytea NOT NULL REFERENCES web_sessions(token_hash) ON DELETE CASCADE,
  platform      text NOT NULL,
  topic         text NOT NULL,
  sandbox       boolean NOT NULL DEFAULT false,
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX devices_user ON devices(user_id);

-- +goose Down
DROP TABLE devices;
