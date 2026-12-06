-- +goose Up
-- Schedules and the policy are files in the project's repository (ADR 0009): .zeus/schedules/<name>.yaml and
-- .zeus/policy.yaml. A schedule row stays as the scheduler's index (its next run is claimed from it); path is its
-- file and mirrored the git blob SHA last written to it or read from it. policy_from is the SHA of the Settings a
-- project's policy file was last written from, so a change in Settings rewrites the file once.
ALTER TABLE schedules ADD COLUMN path text NOT NULL DEFAULT '';
ALTER TABLE schedules ADD COLUMN mirrored text NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN policy_from text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE projects DROP COLUMN policy_from;
ALTER TABLE schedules DROP COLUMN mirrored;
ALTER TABLE schedules DROP COLUMN path;
