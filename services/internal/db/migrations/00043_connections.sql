-- +goose Up
-- A connection is a credential of kind 'connection': a description of the outside system it connects to and what
-- for, and several values, each sealed in its own row under the variable it reaches a run as (ADR 0009, decision 3).
ALTER TABLE credentials ADD COLUMN description text NOT NULL DEFAULT '';

CREATE TABLE credential_values (
  kind          text NOT NULL,
  name          text NOT NULL,
  env           text NOT NULL,
  key           text NOT NULL,
  value_sealed  bytea NOT NULL,
  hint          text NOT NULL DEFAULT '',
  updated_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (kind, name, env, key),
  FOREIGN KEY (kind, name, env) REFERENCES credentials (kind, name, env) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE credential_values;
ALTER TABLE credentials DROP COLUMN description;
