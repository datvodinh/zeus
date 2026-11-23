-- name: PutCredential :exec
INSERT INTO credentials (kind, name, env, provider, value_sealed, expires_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (kind, name, env) DO UPDATE SET provider = $4, value_sealed = $5, expires_at = $6, updated_at = now();

-- name: GetCredentialSealed :one
SELECT * FROM credentials WHERE kind = $1 AND name = $2 AND env = $3;

-- name: FindCredentialSealed :one
SELECT * FROM credentials WHERE kind = $1 AND provider = $2 ORDER BY updated_at DESC LIMIT 1;

-- name: ListCredentialNames :many
SELECT kind, name, env, provider, expires_at, updated_at FROM credentials ORDER BY kind, name;
