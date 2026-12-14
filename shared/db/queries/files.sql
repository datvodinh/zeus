-- name: ListFiles :many
SELECT * FROM project_files WHERE project_id = $1 ORDER BY path;

-- name: GetFile :one
SELECT * FROM project_files WHERE project_id = $1 AND path = $2;

-- name: InsertFile :one
INSERT INTO project_files (project_id, path, blob, sha256, size, actor, thread_id)
VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING RETURNING *;

-- name: UpdateFile :one
-- A new version, only over the version the writer saw.
UPDATE project_files SET blob = $4, sha256 = $5, size = $6, actor = $7, thread_id = $8, version = version + 1, updated_at = now()
WHERE project_id = $1 AND path = $2 AND version = $3 RETURNING *;

-- name: RenameFile :one
UPDATE project_files SET path = sqlc.arg(to_path), version = version + 1, updated_at = now()
WHERE project_id = sqlc.arg(project_id) AND path = sqlc.arg(path) RETURNING *;

-- name: DeleteFileRow :exec
DELETE FROM project_files WHERE project_id = $1 AND path = $2;

-- name: ProjectFilesSize :one
SELECT coalesce(sum(size), 0)::bigint FROM project_files WHERE project_id = $1;

-- name: SetConflictOf :exec
UPDATE project_files SET conflict_of = $3 WHERE project_id = $1 AND path = $2;

-- name: KeepFileVersion :exec
INSERT INTO project_file_versions (project_id, path, version, blob, sha256, size, actor, thread_id, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT DO NOTHING;

-- name: FileVersionsOf :many
SELECT * FROM project_file_versions WHERE project_id = $1 AND path = $2 ORDER BY version DESC;

-- name: GetFileVersion :one
SELECT * FROM project_file_versions WHERE project_id = $1 AND path = $2 AND version = $3;

-- name: DropFileVersion :exec
DELETE FROM project_file_versions WHERE project_id = $1 AND path = $2 AND version = $3;

-- name: OldFileVersions :many
-- Versions past the 10 newest of their file, or older than 30 days.
SELECT * FROM (
  SELECT v.*, row_number() OVER (PARTITION BY project_id, path ORDER BY version DESC) AS n FROM project_file_versions v
) x WHERE x.n > 10 OR x.updated_at < now() - interval '30 days';

-- name: MoveFileVersions :exec
UPDATE project_file_versions SET path = sqlc.arg(to_path) WHERE project_id = sqlc.arg(project_id) AND path = sqlc.arg(path);

-- name: OldTrash :many
-- Deleted more than 30 days ago.
SELECT * FROM project_files WHERE path LIKE '.trash/%' AND updated_at < now() - interval '30 days';

-- name: AllFiles :many
SELECT * FROM project_files ORDER BY project_id, path;

-- name: AddUpload :exec
INSERT INTO file_uploads (id, project_id, path) VALUES ($1, $2, $3);

-- name: GetUpload :one
SELECT * FROM file_uploads WHERE id = $1;

-- name: MoveFileBytes :exec
-- Where a file's bytes are kept changes (the bucket to git), not the file: same version, same content.
UPDATE project_files SET blob = sqlc.arg(to_blob)
WHERE project_id = sqlc.arg(project_id) AND path = sqlc.arg(path) AND blob = sqlc.arg(blob);
