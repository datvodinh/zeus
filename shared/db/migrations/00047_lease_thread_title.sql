-- +goose Up
-- The title of the thread a lease's run works on, as the project side sent it: for a project on its computer the
-- broker holds neither the run nor the thread, so Credentials › Leases now could not name it.
ALTER TABLE leases ADD COLUMN thread_title text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE leases DROP COLUMN thread_title;
