-- +goose Up
-- Sessions talk: messages between threads, kept once and delivered to the target's inbox.

ALTER TABLE threads ADD COLUMN inbound text NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN session_visibility text NOT NULL DEFAULT 'env';

CREATE TABLE conversations (
  id          text PRIMARY KEY,
  project_id  text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  rounds      int NOT NULL DEFAULT 0,
  allowed     boolean NOT NULL DEFAULT false,
  closed      boolean NOT NULL DEFAULT false,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE peer_messages (
  id           text PRIMARY KEY,
  conv_id      text NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
  project_id   text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  from_thread  text NOT NULL,
  to_thread    text NOT NULL,
  trust        text NOT NULL,
  mode         text NOT NULL,
  text         text NOT NULL,
  reply_to     text,
  hop          int NOT NULL DEFAULT 1,
  state        text NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX peer_messages_conv ON peer_messages(conv_id, created_at);
CREATE INDEX peer_messages_from ON peer_messages(from_thread, created_at);
CREATE INDEX peer_messages_to ON peer_messages(to_thread, created_at);

-- +goose Down
DROP TABLE peer_messages, conversations;
ALTER TABLE projects DROP COLUMN session_visibility;
ALTER TABLE threads DROP COLUMN inbound;
