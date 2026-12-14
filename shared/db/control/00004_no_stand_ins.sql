-- +goose Up
-- No stand-ins (connectors P7, D20; secrets.md, Connections): every connection's values reach the run as they are,
-- so a connection is what a plain one was. Its hosts stay, for the run's brief and egress allowlist.
ALTER TABLE credentials DROP COLUMN plain;

-- +goose Down
ALTER TABLE credentials ADD COLUMN plain boolean NOT NULL DEFAULT true;
