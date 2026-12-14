-- +goose Up
-- Values in OpenBao (connectors P4; secrets.md, Storage): the broker moved every sealed value into OpenBao's key-value
-- store just before this (lease.Move) and emptied it here. A value left means the move did not run: stop.
-- +goose StatementBegin
DO $$ BEGIN
  IF EXISTS (SELECT 1 FROM credentials WHERE length(value_sealed) > 0)
    OR EXISTS (SELECT 1 FROM credential_values WHERE length(value_sealed) > 0) THEN
    RAISE EXCEPTION 'credential values are still sealed in Postgres: start the broker with OpenBao to move them first';
  END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE credentials DROP COLUMN value_sealed, DROP COLUMN sealed_as;
ALTER TABLE credential_values DROP COLUMN value_sealed, DROP COLUMN sealed_as;

-- +goose Down
-- The columns come back empty: the values stay in OpenBao.
ALTER TABLE credentials ADD COLUMN value_sealed bytea NOT NULL DEFAULT '', ADD COLUMN sealed_as text NOT NULL DEFAULT '';
ALTER TABLE credential_values ADD COLUMN value_sealed bytea NOT NULL DEFAULT '', ADD COLUMN sealed_as text NOT NULL DEFAULT '';
