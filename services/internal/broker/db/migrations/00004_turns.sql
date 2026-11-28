-- +goose Up
-- A thread between turns is idle: still working or review ready, with no turn running. Done means resolved.
ALTER TABLE threads ADD COLUMN in_turn boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE threads DROP COLUMN in_turn;
