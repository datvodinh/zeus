-- +goose Up
-- What a run was given to start with, kept until its agent's first event is stored. A run sent to its computer again
-- gets the same words, and so does the thread's next run when this one ended before its agent began.
ALTER TABLE runs ADD COLUMN prompt text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE runs DROP COLUMN prompt;
