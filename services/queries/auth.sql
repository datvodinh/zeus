-- name: CountUsers :one
SELECT count(*) FROM users;

-- name: CreateUser :exec
INSERT INTO users (id, name) VALUES ($1, $2);

-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: FirstUser :one
SELECT * FROM users ORDER BY created_at LIMIT 1;

-- name: AddPasskey :exec
INSERT INTO passkeys (id, user_id, credential) VALUES ($1, $2, $3);

-- name: UpdatePasskey :exec
UPDATE passkeys SET credential = $2 WHERE id = $1;

-- name: ListPasskeys :many
SELECT * FROM passkeys WHERE user_id = $1 ORDER BY created_at;

-- name: AddRecoveryCode :exec
INSERT INTO recovery_codes (user_id, code_hash) VALUES ($1, $2);

-- name: UseRecoveryCode :one
UPDATE recovery_codes SET used_at = now() WHERE code_hash = $1 AND used_at IS NULL RETURNING user_id;

-- name: CreateWebSession :exec
INSERT INTO web_sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3);

-- name: GetWebSession :one
SELECT s.user_id, u.name FROM web_sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: DeleteWebSession :exec
DELETE FROM web_sessions WHERE token_hash = $1;
