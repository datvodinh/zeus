-- +goose Up
-- The policy file the project side trusts, a project's: the blob SHA and body of .zeus/policy.yaml as the state
-- writer wrote it from Settings (written_from is that render's SHA) or as a pull request a person allowed merged it.
-- Any other version on the integration branch is put back.
CREATE TABLE policy_files (
  project_id   text PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
  written_from text NOT NULL DEFAULT '',
  sha          text NOT NULL DEFAULT '',
  body         text NOT NULL DEFAULT ''
);

-- +goose Down
DROP TABLE policy_files;
