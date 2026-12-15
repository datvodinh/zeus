-- +goose Up
-- rendered is the git blob SHA of the file a schedule's row renders to when the row and its file last agreed, so
-- the mirror writes only after the row changed here, never over a file the read-back just took.
ALTER TABLE schedules ADD COLUMN rendered text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE schedules DROP COLUMN rendered;
