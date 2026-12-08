-- name: CreateQuestion :one
INSERT INTO questions (id, project_id, thread_id, run_id, source, approval_id, body)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: GetQuestion :one
SELECT * FROM questions WHERE id = $1;

-- name: QuestionByApproval :one
SELECT * FROM questions WHERE approval_id = $1;

-- name: OpenQuestions :many
SELECT * FROM questions WHERE state = 'open' ORDER BY created_at;

-- name: OpenQuestionsForThread :many
SELECT * FROM questions WHERE state = 'open' AND thread_id = $1 ORDER BY created_at;

-- name: SetQuestion :one
UPDATE questions SET state = $2, body = $3, answered_at = now() WHERE id = $1 AND state = 'open' RETURNING *;

-- name: QuestionsOfProject :many
SELECT * FROM questions WHERE project_id = $1 ORDER BY created_at;
