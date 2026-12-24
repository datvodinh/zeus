-- +goose Up
-- core says which core (docs/projects/durable-core) a project's agents use from their next run on, and which one a run
-- uses: 0 the one there was, 1 the one with a journal.
ALTER TABLE projects ADD COLUMN core integer NOT NULL DEFAULT 0;
ALTER TABLE runs ADD COLUMN core integer NOT NULL DEFAULT 0;

-- The questions that wait on a card, by their ids, so that one that is asked again finds its own.
ALTER TABLE approvals ADD COLUMN calls text[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE approvals DROP COLUMN calls;
ALTER TABLE runs DROP COLUMN core;
ALTER TABLE projects DROP COLUMN core;
