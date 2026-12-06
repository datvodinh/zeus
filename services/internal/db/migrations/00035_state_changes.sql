-- +goose Up
-- State the project keeps in its repository's .zeus/ folder (ADR 0009), waiting to be committed to the integration
-- branch: one row a path, the latest write. A row goes once its commit is on the git host; version guards a write
-- that arrives while the commit is made.
CREATE TABLE state_changes (
    id bigserial PRIMARY KEY,
    project_id text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    path text NOT NULL,
    body bytea NOT NULL DEFAULT '',
    deleted boolean NOT NULL DEFAULT false,
    message text NOT NULL DEFAULT '',
    version integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (project_id, path)
);

-- +goose Down
DROP TABLE state_changes;
