-- name: PutCredential :exec
INSERT INTO credentials (kind, name, env, provider, value_sealed, expires_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (kind, name, env) DO UPDATE SET provider = $4, value_sealed = $5, expires_at = $6, updated_at = now();

-- name: GetCredentialSealed :one
SELECT * FROM credentials WHERE kind = $1 AND name = $2 AND env = $3;

-- name: ListCredentialsSealed :many
SELECT kind, name, env, value_sealed FROM credentials ORDER BY kind, name, env;

-- name: SetCredentialSealed :exec
UPDATE credentials SET value_sealed = $4 WHERE kind = $1 AND name = $2 AND env = $3;

-- name: ListCredentialNames :many
SELECT kind, name, env, provider, expires_at, updated_at FROM credentials ORDER BY kind, name;

-- name: ListCredentialInfo :many
SELECT kind, name, env, provider, expires_at, updated_at, machines, agents, lease_s, ask_each_time, hint, description, hosts, plain
FROM credentials ORDER BY env, kind, name;

-- name: SetCredentialScope :exec
UPDATE credentials SET machines = $4, agents = $5, lease_s = $6, ask_each_time = $7, hint = CASE WHEN sqlc.arg(hint)::text = '' THEN hint ELSE sqlc.arg(hint)::text END
WHERE kind = $1 AND name = $2 AND env = $3;

-- name: GetCredentialScope :one
SELECT kind, name, env, provider, machines, agents, lease_s, ask_each_time FROM credentials WHERE kind = $1 AND name = $2 AND env = $3;

-- name: ListCredentialsForEnv :many
SELECT kind, name, env, provider, machines, agents, lease_s, ask_each_time, hosts, plain FROM credentials
WHERE kind IN ('connection', 'env_var', 'ssh_key', 'login', 'secret') AND env = $1 ORDER BY name;

-- name: DeleteCredential :exec
DELETE FROM credentials WHERE kind = $1 AND name = $2 AND env = $3;

-- name: AddLease :exec
INSERT INTO leases (id, kind, name, env, run_id, machine_id, harness, expires_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ListLiveLeases :many
SELECT l.*, coalesce(m.name, '') AS machine_name, coalesce(t.title, '') AS thread_title
FROM leases l LEFT JOIN machines m ON m.id = l.machine_id LEFT JOIN runs r ON r.id = l.run_id LEFT JOIN threads t ON t.id = r.thread_id
WHERE l.revoked_at IS NULL AND l.expires_at > now() AND (r.state IS NULL OR r.state IN ('queued', 'starting', 'running', 'handing_off'))
ORDER BY l.issued_at;

-- name: RevokeLeases :many
UPDATE leases SET revoked_at = now() WHERE kind = $1 AND name = $2 AND env = $3 AND revoked_at IS NULL RETURNING run_id;

-- name: RevokeRunLeases :exec
UPDATE leases SET revoked_at = now() WHERE run_id = $1 AND revoked_at IS NULL;

-- name: LeaseRevoked :one
SELECT count(*)::int FROM leases WHERE run_id = $1 AND revoked_at IS NOT NULL AND kind = $2 AND name = $3;

-- name: SetCredentialDescription :exec
UPDATE credentials SET description = $4 WHERE kind = $1 AND name = $2 AND env = $3;

-- name: SetCredentialHosts :exec
UPDATE credentials SET hosts = $4, plain = $5 WHERE kind = $1 AND name = $2 AND env = $3;

-- name: PutCredentialValue :exec
INSERT INTO credential_values (kind, name, env, key, value_sealed, hint) VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (kind, name, env, key) DO UPDATE SET value_sealed = $5, hint = $6, updated_at = now();

-- name: KeepCredentialValues :exec
-- Removes the values of a credential whose keys are not in keep.
DELETE FROM credential_values WHERE kind = $1 AND name = $2 AND env = $3 AND key <> ALL(sqlc.arg(keep)::text[]);

-- name: ListCredentialValuesSealed :many
SELECT kind, name, env, key, value_sealed FROM credential_values WHERE kind = $1 AND name = $2 AND env = $3 ORDER BY key;

-- name: ListAllCredentialValuesSealed :many
SELECT kind, name, env, key, value_sealed FROM credential_values ORDER BY kind, name, env, key;

-- name: SetCredentialValueSealed :exec
UPDATE credential_values SET value_sealed = $5 WHERE kind = $1 AND name = $2 AND env = $3 AND key = $4;

-- name: ListCredentialKeys :many
SELECT kind, name, env, key, hint FROM credential_values ORDER BY kind, name, env, key;
