-- +goose Up
-- Schedules and the policy are files in the repository (.zeus/schedules/<name>.yaml, .zeus/policy.yaml); a schedule
-- row stays as the scheduler's index. path is the file and mirrored the git blob SHA last written or read; policy_from
-- is the Settings SHA the policy file was written from, so a change in Settings rewrites it once.
ALTER TABLE schedules ADD COLUMN path text NOT NULL DEFAULT '';
ALTER TABLE schedules ADD COLUMN mirrored text NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN policy_from text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE projects DROP COLUMN policy_from;
ALTER TABLE schedules DROP COLUMN mirrored;
ALTER TABLE schedules DROP COLUMN path;
