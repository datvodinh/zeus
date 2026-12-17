-- name: GetArtifact :one
SELECT * FROM artifacts WHERE project_id = $1 AND name = $2;

-- name: ListArtifacts :many
SELECT * FROM artifacts WHERE project_id = $1 ORDER BY updated_at DESC, name;

-- name: InsertArtifact :one
INSERT INTO artifacts (project_id, name, kind, title, thread_id)
VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING RETURNING *;

-- name: SetArtifactLive :one
-- The next version goes live only over the version it was made from. A later run of the schedule that made it takes
-- it on (thread_id); every other version leaves it with its thread (an empty thread_id).
UPDATE artifacts SET version = sqlc.arg(version), kind = sqlc.arg(kind), title = sqlc.arg(title), updated_at = now(),
  thread_id = CASE WHEN sqlc.arg(thread_id)::text = '' THEN thread_id ELSE sqlc.arg(thread_id)::text END
WHERE project_id = sqlc.arg(project_id) AND name = sqlc.arg(name) AND version = sqlc.arg(version) - 1 RETURNING *;

-- name: InsertArtifactVersion :exec
INSERT INTO artifact_versions (project_id, name, version, kind, title, note, entry, files, size, excerpt, thread_id, run_id, actor)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: GetArtifactVersion :one
SELECT * FROM artifact_versions WHERE project_id = $1 AND name = $2 AND version = $3;

-- name: ArtifactsSize :one
SELECT coalesce(sum(size), 0)::bigint FROM artifact_versions WHERE project_id = $1;

-- name: ArtifactVersionsSince :one
SELECT count(*) FROM artifact_versions WHERE project_id = $1 AND name = $2 AND created_at > $3;

-- name: ListArtifactsLive :many
-- Every artifact of a project with its live version, newest first.
SELECT a.project_id, a.name, a.thread_id, a.created_at, a.updated_at, a.rows_at, v.version, v.kind, v.title, v.note,
       v.entry, v.size, v.excerpt
FROM artifacts a
JOIN artifact_versions v ON v.project_id = a.project_id AND v.name = a.name AND v.version = a.version
WHERE a.project_id = $1
ORDER BY a.updated_at DESC, a.name;

-- name: ListArtifactVersions :many
SELECT version, kind, title, note, entry, thread_id, actor, created_at FROM artifact_versions
WHERE project_id = $1 AND name = $2 ORDER BY version DESC LIMIT 500;

-- name: DeleteArtifact :exec
DELETE FROM artifacts WHERE project_id = $1 AND name = $2;

-- name: ArtifactShasElsewhere :many
-- The files' contents that some other artifact of the project still keeps, as a version or a proposal.
SELECT DISTINCT (f->>'sha256')::text AS sha256 FROM (
  SELECT v.files FROM artifact_versions v WHERE v.project_id = sqlc.arg(project_id) AND v.name <> sqlc.arg(name)
  UNION ALL SELECT p.files FROM artifact_proposals p
  WHERE p.project_id = sqlc.arg(project_id) AND p.name <> sqlc.arg(name) AND p.state = 'pending'
) k, jsonb_array_elements(k.files) f;

-- name: ArtifactShas :many
SELECT DISTINCT (f->>'sha256')::text AS sha256 FROM (
  SELECT v.files FROM artifact_versions v WHERE v.project_id = sqlc.arg(project_id) AND v.name = sqlc.arg(name)
  UNION ALL SELECT p.files FROM artifact_proposals p WHERE p.project_id = sqlc.arg(project_id) AND p.name = sqlc.arg(name)
) k, jsonb_array_elements(k.files) f;

-- name: InsertArtifactComment :one
INSERT INTO artifact_comments (id, project_id, name, version, anchor, label, body, author, author_name, reply_to, thread_id, to_agent)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING *;

-- name: GetArtifactComment :one
SELECT * FROM artifact_comments WHERE id = $1;

-- name: ListArtifactComments :many
SELECT * FROM artifact_comments WHERE project_id = $1 AND name = $2 ORDER BY created_at, id LIMIT 1000;

-- name: AnswerArtifactComment :one
UPDATE artifact_comments SET answered = true, answered_in = $2 WHERE id = $1 RETURNING *;

-- name: CommentsToAgentSince :one
SELECT count(*) FROM artifact_comments WHERE project_id = $1 AND name = $2 AND to_agent AND created_at > $3;

-- name: InsertArtifactProposal :one
INSERT INTO artifact_proposals (id, project_id, name, base, kind, title, note, entry, files, size, excerpt, thread_id, run_id, actor)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14) RETURNING *;

-- name: GetArtifactProposal :one
SELECT * FROM artifact_proposals WHERE id = $1;

-- name: PendingArtifactProposals :one
SELECT count(*) FROM artifact_proposals WHERE project_id = $1 AND name = $2 AND state = 'pending';

-- name: DecideArtifactProposal :one
-- A proposal is decided once.
UPDATE artifact_proposals SET state = $2, reason = $3, version = $4, decided_at = now()
WHERE id = $1 AND state = 'pending' RETURNING *;

-- name: ListArtifactRows :many
SELECT * FROM artifact_rows WHERE project_id = $1 AND name = $2 ORDER BY key LIMIT 1000;

-- name: CountArtifactRows :one
-- The rows a put would leave besides its own key.
SELECT count(*) FROM artifact_rows WHERE project_id = $1 AND name = $2 AND key <> $3;

-- name: PutArtifactRow :one
INSERT INTO artifact_rows (project_id, name, key, value, by_name) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (project_id, name, key) DO UPDATE SET value = excluded.value, by_name = excluded.by_name, updated_at = now()
RETURNING *;

-- name: DeleteArtifactRow :execrows
DELETE FROM artifact_rows WHERE project_id = $1 AND name = $2 AND key = $3;

-- name: TouchArtifactRows :one
UPDATE artifacts SET rows_at = now() WHERE project_id = $1 AND name = $2 RETURNING *;
