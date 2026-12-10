-- +goose Up
-- How far the pairing a setup code started has got, for the app that made the code (contract v1.62). id names the
-- code on the fleet stream, which never carries the code itself. A computer whose pairing ended before you approved
-- it is 'expired' in machines.status: it is never approved, until it pairs again with a new code.
ALTER TABLE setup_codes ADD COLUMN id text;
ALTER TABLE setup_codes ADD COLUMN state text NOT NULL DEFAULT 'waiting';
ALTER TABLE setup_codes ADD COLUMN failure text NOT NULL DEFAULT '';
CREATE UNIQUE INDEX setup_codes_id ON setup_codes(id);
CREATE INDEX setup_codes_machine ON setup_codes(machine_id);

-- +goose Down
DROP INDEX setup_codes_machine;
DROP INDEX setup_codes_id;
ALTER TABLE setup_codes DROP COLUMN failure;
ALTER TABLE setup_codes DROP COLUMN state;
ALTER TABLE setup_codes DROP COLUMN id;
UPDATE machines SET status = 'pending' WHERE status = 'expired';
