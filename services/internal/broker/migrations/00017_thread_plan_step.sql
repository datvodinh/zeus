-- +goose Up
-- The current step's text, from the thread's latest plan: its status line and its Threads row (contract 19).
ALTER TABLE threads ADD COLUMN plan_step text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE threads DROP COLUMN plan_step;
