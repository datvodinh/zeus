-- +goose Up
-- A project's one GitHub repository (ADR 0009). A project made before it keeps its list of repositories and gets
-- the one it had, if it had exactly one; the others choose in the app.
ALTER TABLE projects ADD COLUMN repository text NOT NULL DEFAULT '';
UPDATE projects SET repository = repos[1] WHERE cardinality(repos) = 1;
CREATE UNIQUE INDEX projects_repository ON projects (repository) WHERE repository <> '';

-- +goose Down
DROP INDEX projects_repository;
ALTER TABLE projects DROP COLUMN repository;
