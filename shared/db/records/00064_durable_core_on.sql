-- +goose Up
-- Every project is on the durable core (docs/projects/durable-core): a thread from its next run on, its coordinator from
-- the next wake on. The way back is a project's core set to 0.
UPDATE projects SET core = 1;

-- +goose Down
UPDATE projects SET core = 0;
