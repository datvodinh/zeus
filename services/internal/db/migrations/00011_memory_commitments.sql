-- +goose Up
-- Commitments carry a due time; the broker wakes the coordinator once when one comes due. A kept commitment is done.
-- Status adds done (a kept commitment).
ALTER TABLE memory_entries ADD COLUMN due_at timestamptz, ADD COLUMN reminded_at timestamptz;
CREATE INDEX memory_entries_due ON memory_entries(due_at) WHERE kind = 'commitment' AND status = 'active' AND reminded_at IS NULL;

-- +goose Down
DROP INDEX memory_entries_due;
ALTER TABLE memory_entries DROP COLUMN due_at, DROP COLUMN reminded_at;
