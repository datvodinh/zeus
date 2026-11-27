-- +goose Up
-- The card's "2 of 5", from the thread's latest plan.
ALTER TABLE threads ADD COLUMN plan_now integer NOT NULL DEFAULT 0;
ALTER TABLE threads ADD COLUMN plan_total integer NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE threads DROP COLUMN plan_total;
ALTER TABLE threads DROP COLUMN plan_now;
