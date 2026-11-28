-- name: CreateConversation :one
INSERT INTO conversations (id, project_id) VALUES ($1, $2) RETURNING *;

-- name: GetConversation :one
SELECT * FROM conversations WHERE id = $1;

-- name: BumpConversationRounds :one
UPDATE conversations SET rounds = rounds + 1 WHERE id = $1 RETURNING *;

-- name: AllowConversation :exec
UPDATE conversations SET allowed = true WHERE id = $1;

-- name: CloseConversation :exec
UPDATE conversations SET closed = true WHERE id = $1;

-- name: CreatePeerMessage :one
INSERT INTO peer_messages (id, conv_id, project_id, from_thread, to_thread, trust, mode, text, reply_to, hop, state)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING *;

-- name: GetPeerMessage :one
SELECT * FROM peer_messages WHERE id = $1;

-- name: SetPeerMessageState :exec
UPDATE peer_messages SET state = $2 WHERE id = $1;

-- name: FirstReply :one
SELECT * FROM peer_messages WHERE reply_to = sqlc.arg(msg)::text AND state = 'delivered' ORDER BY created_at LIMIT 1;

-- name: CountSentSince :one
SELECT count(*) FROM peer_messages WHERE from_thread = $1 AND created_at > $2;

-- name: CountPendingInbox :one
SELECT count(*) FROM peer_messages WHERE to_thread = $1 AND state = 'held';

-- name: SetThreadInbound :one
UPDATE threads SET inbound = $2, updated_at = now() WHERE id = $1 RETURNING *;

-- name: ListProjectThreads :many
SELECT * FROM threads WHERE project_id = $1 ORDER BY updated_at DESC;

-- name: LastPeerMessageBetween :one
SELECT * FROM peer_messages WHERE from_thread = $1 AND to_thread = $2 AND created_at > now() - interval '10 minutes'
ORDER BY created_at DESC LIMIT 1;
