-- +goose Up
-- The broker's last tick, one row: after a restart, a computer last seen before it has been away since then
-- (less the time the broker was down), so a restart does not start every standby's wait again.
CREATE TABLE broker_clock (
  one      boolean PRIMARY KEY DEFAULT true CHECK (one),
  alive_at timestamptz NOT NULL
);

-- The latest event of each item on a shared stream (the Inbox, the list of projects) for projects on their
-- computers, with the seq the broker gave it: after a restart an app still sees the card while the computer is off.
CREATE TABLE shared_kept (
  stream     text NOT NULL,
  item       text NOT NULL,
  machine_id text NOT NULL DEFAULT '',
  seq        bigint NOT NULL,
  event      bytea NOT NULL,
  PRIMARY KEY (stream, item)
);

-- How far the broker read each computer's own shared streams.
CREATE TABLE shared_marks (
  machine_id text NOT NULL,
  stream     text NOT NULL,
  seq        bigint NOT NULL,
  PRIMARY KEY (machine_id, stream)
);

-- +goose Down
DROP TABLE shared_marks;
DROP TABLE shared_kept;
DROP TABLE broker_clock;
