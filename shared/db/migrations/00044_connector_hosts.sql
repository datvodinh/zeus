-- +goose Up
-- A connection names the hosts its values are sent to: a run gets a stand-in for each value, and its egress proxy
-- puts the value in only for those hosts. A plain connection's values reach the run as they are. The connections made
-- before this have no hosts, so they stay plain until you name them.
ALTER TABLE credentials ADD COLUMN hosts text[] NOT NULL DEFAULT '{}';
ALTER TABLE credentials ADD COLUMN plain boolean NOT NULL DEFAULT false;
UPDATE credentials SET plain = true WHERE kind = 'connection';

-- +goose Down
ALTER TABLE credentials DROP COLUMN plain;
ALTER TABLE credentials DROP COLUMN hosts;
