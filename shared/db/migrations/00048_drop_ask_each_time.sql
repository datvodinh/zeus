-- +goose Up
-- "Ask each time" decided nothing: no approval read it, so it leaves the wire and the table (contract v1.67).
ALTER TABLE credentials DROP COLUMN ask_each_time;

-- +goose Down
ALTER TABLE credentials ADD COLUMN ask_each_time boolean NOT NULL DEFAULT false;
