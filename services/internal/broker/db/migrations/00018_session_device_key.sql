-- +goose Up
-- A native app's device key (P-256, kept in the device's secure hardware): the session confirms with it instead of a
-- passkey where the app cannot use passkeys for the broker's host. Set once per session.
ALTER TABLE web_sessions ADD COLUMN device_key bytea;

-- +goose Down
ALTER TABLE web_sessions DROP COLUMN device_key;
