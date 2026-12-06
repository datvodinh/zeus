-- +goose Up
-- Memory is files in the project's repository (ADR 0009, .zeus/memory/<kind>/<slug>.md); these rows become their
-- index, rebuilt from the files. path is an entry's file, mirrored the git blob SHA of what was last written to it or
-- read from it, so a file changed elsewhere is told apart. copied_from is the workspace entry a project's copy came
-- from (workspace memory moves into each project), pull the pull request a proposal is.
ALTER TABLE memory_entries ADD COLUMN path text NOT NULL DEFAULT '';
ALTER TABLE memory_entries ADD COLUMN mirrored text NOT NULL DEFAULT '';
ALTER TABLE memory_entries ADD COLUMN copied_from text NOT NULL DEFAULT '';
ALTER TABLE memory_entries ADD COLUMN pull integer NOT NULL DEFAULT 0;
CREATE INDEX memory_entries_path ON memory_entries (project_id, path) WHERE path <> '';

-- +goose Down
DROP INDEX memory_entries_path;
ALTER TABLE memory_entries DROP COLUMN pull;
ALTER TABLE memory_entries DROP COLUMN copied_from;
ALTER TABLE memory_entries DROP COLUMN mirrored;
ALTER TABLE memory_entries DROP COLUMN path;
