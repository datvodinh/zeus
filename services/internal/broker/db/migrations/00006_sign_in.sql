-- +goose Up
-- A thread waiting on a computer's sign-in points at the Inbox Sign In item.
ALTER TABLE threads ADD COLUMN sign_in text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE threads DROP COLUMN sign_in;
