-- name: PutCredential :exec
-- A credential's row: its value is in OpenBao.
INSERT INTO credentials (kind, name, provider, expires_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (kind, name) DO UPDATE SET provider = $3, expires_at = $4, updated_at = now();

-- name: ListCredentialNames :many
SELECT kind, name, provider, expires_at, updated_at FROM credentials ORDER BY kind, name;

-- name: ListCredentialInfo :many
SELECT kind, name, provider, expires_at, updated_at, machines, hint, description, hosts
FROM credentials ORDER BY kind, name;

-- name: SetCredentialScope :exec
UPDATE credentials SET machines = $3, hint = CASE WHEN sqlc.arg(hint)::text = '' THEN hint ELSE sqlc.arg(hint)::text END
WHERE kind = $1 AND name = $2;

-- name: GetCredentialScope :one
SELECT kind, name, provider, machines FROM credentials WHERE kind = $1 AND name = $2;

-- name: ListRunCredentials :many
SELECT kind, name, provider, machines, hosts FROM credentials WHERE kind = 'connection' ORDER BY name;

-- name: DeleteCredential :exec
DELETE FROM credentials WHERE kind = $1 AND name = $2;

-- name: AddLease :exec
INSERT INTO leases (id, kind, name, run_id, machine_id, harness, expires_at, thread_title, thread_id) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: RenewLease :execrows
UPDATE leases SET expires_at = $4 WHERE run_id = $1 AND kind = $2 AND name = $3 AND revoked_at IS NULL;

-- name: ListLiveLeases :many
SELECT l.id, l.kind, l.name, l.run_id, l.machine_id, l.harness, l.issued_at, l.expires_at, l.revoked_at,
  coalesce(m.name, '') AS machine_name, l.thread_title, l.thread_id
FROM leases l LEFT JOIN machines m ON m.id = l.machine_id
WHERE l.revoked_at IS NULL AND l.expires_at > now()
ORDER BY l.issued_at;

-- name: RevokeLeases :many
UPDATE leases SET revoked_at = now() WHERE kind = $1 AND name = $2 AND revoked_at IS NULL RETURNING run_id;

-- name: RevokeRunLeases :exec
UPDATE leases SET revoked_at = now() WHERE run_id = $1 AND revoked_at IS NULL;

-- name: LeaseRevoked :one
SELECT count(*)::int FROM leases WHERE run_id = $1 AND revoked_at IS NOT NULL AND kind = $2 AND name = $3;

-- name: SetCredentialDescription :exec
UPDATE credentials SET description = $3 WHERE kind = $1 AND name = $2;

-- name: SetCredentialHosts :exec
UPDATE credentials SET hosts = $3 WHERE kind = $1 AND name = $2;

-- name: PutCredentialKey :exec
-- One variable of a connection with its hint; the value is in OpenBao.
INSERT INTO credential_values (kind, name, key, hint) VALUES ($1, $2, $3, $4)
ON CONFLICT (kind, name, key) DO UPDATE SET hint = $4, updated_at = now();

-- name: KeepCredentialValues :exec
-- Removes the values of a credential whose keys are not in keep.
DELETE FROM credential_values WHERE kind = $1 AND name = $2 AND key <> ALL(sqlc.arg(keep)::text[]);

-- name: ListCredentialKeys :many
SELECT kind, name, key, hint FROM credential_values ORDER BY kind, name, key;

-- name: AllowConnection :exec
INSERT INTO connection_uses (name, thread_id, schedule_id, project_id, project_name, title)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (name, thread_id, schedule_id) DO UPDATE SET project_name = excluded.project_name, title = excluded.title;

-- name: ReleaseThreadUses :exec
DELETE FROM connection_uses WHERE thread_id = $1 AND thread_id <> '' AND (sqlc.arg(name)::text = '' OR name = sqlc.arg(name));

-- name: ReleaseScheduleUses :exec
DELETE FROM connection_uses WHERE schedule_id = $1 AND schedule_id <> '';

-- name: ListConnectionUses :many
SELECT name, thread_id, schedule_id, project_id, project_name, title, since FROM connection_uses ORDER BY since;

-- name: ThreadUsesOf :many
SELECT name, thread_id, schedule_id, project_id, project_name, title, since FROM connection_uses
WHERE name = $1 AND thread_id <> '' AND (sqlc.arg(thread)::text = '' OR thread_id = sqlc.arg(thread));

-- name: DeleteConnectionUses :many
DELETE FROM connection_uses WHERE name = $1 RETURNING name, thread_id, schedule_id, project_id, project_name, title, since;

-- name: RevokeThreadLeases :many
UPDATE leases SET revoked_at = now() WHERE kind = 'connection' AND name = $1 AND thread_id = $2 AND revoked_at IS NULL RETURNING run_id;
