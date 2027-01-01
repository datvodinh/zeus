-- name: CreateProject :one
INSERT INTO projects (id, name, instructions) VALUES ($1, $2, $3) RETURNING *;

-- name: ListProjects :many
SELECT p.*, (SELECT count(*) FROM threads t WHERE t.project_id = p.id AND t.state = 'needs_you')::int AS needs_you
FROM projects p ORDER BY p.created_at;

-- name: GetProject :one
SELECT * FROM projects WHERE id = $1;

-- name: GetProjectMemory :one
SELECT memory FROM projects WHERE id = $1;

-- name: SetProjectMemory :exec
UPDATE projects SET memory = $2 WHERE id = $1;

-- name: CreateProjectScoped :one
INSERT INTO projects (id, name, instructions, repos, machines, session_visibility, icon, color, avatar, repository) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING *;

-- name: ListProjectOutputs :many
SELECT e.body, e.ts, t.id AS thread_id, t.title AS thread_title
FROM events e JOIN threads t ON e.stream = 'thread:' || t.id
WHERE t.project_id = $1 AND e.id LIKE 'out:%'
ORDER BY e.ts DESC LIMIT 500;

-- name: UpdateProject :one
UPDATE projects SET name = $2, instructions = $3, repos = $4, session_visibility = $5, icon = $6, color = $7
WHERE id = $1 RETURNING *;

-- name: AllowProjectMachine :exec
-- Always Allow: the machine joins the ones the project uses without asking.
UPDATE projects SET machines = array_append(machines, sqlc.arg(machine)::text)
WHERE id = sqlc.arg(id) AND NOT (sqlc.arg(machine)::text = ANY (machines));

-- name: RevokeProjectMachines :one
UPDATE projects SET machines = ARRAY(SELECT m FROM unnest(machines) m WHERE NOT (m = ANY (sqlc.arg(machines)::text[])))
WHERE id = sqlc.arg(id) RETURNING *;

-- name: SetProjectReadable :one
-- The list without the removed ones, then with the added ones at its end.
UPDATE projects SET readable = ARRAY(SELECT r FROM unnest(readable) r
  WHERE NOT (r = ANY (sqlc.arg(removed)::text[])) AND NOT (r = ANY (sqlc.arg(added)::text[]))) || sqlc.arg(added)::text[]
WHERE id = sqlc.arg(id) RETURNING *;

-- name: MachinesOnceIn :many
-- The machines a project's open threads were allowed once (Needs.granted).
SELECT DISTINCT g.id::text AS id FROM threads t,
  jsonb_array_elements_text(CASE WHEN jsonb_typeof(t.needs->'granted') = 'array' THEN t.needs->'granted' ELSE '[]'::jsonb END) AS g(id)
WHERE t.project_id = $1 AND t.state <> 'done' ORDER BY 1;

-- name: ProjectAvatars :many
SELECT id, avatar FROM projects;

-- name: SetProjectAvatar :exec
UPDATE projects SET avatar = $2 WHERE id = $1;

-- name: SetProjectFlags :one
UPDATE projects SET pinned = $2, muted = $3, archived = $4 WHERE id = $1 RETURNING *;

-- name: CloseProjectCard :exec
UPDATE projects SET closed = array_append(closed, sqlc.arg(card)::text)
WHERE id = sqlc.arg(id) AND NOT (sqlc.arg(card)::text = ANY (closed));

-- name: SetProjectRead :exec
UPDATE projects SET read_seq = GREATEST(read_seq, $2) WHERE id = $1;

-- name: CountUnread :one
SELECT count(DISTINCT id)::int FROM events
WHERE stream = sqlc.arg(stream) AND seq > sqlc.arg(after) AND kind = 'chat.message'
  AND coalesce(body->'chatMessage'->>'author', '') <> 'human';

-- name: CountOpenQuestionsIn :one
SELECT count(*)::int FROM questions WHERE state = 'open' AND project_id = $1;

-- name: CountActiveThreadsIn :one
SELECT count(*)::int FROM threads t WHERE t.in_turn AND t.state = 'working' AND t.project_id = $1
  AND NOT EXISTS (SELECT 1 FROM questions q WHERE q.thread_id = t.id AND q.state = 'open');

-- name: CountOpenThreadsIn :one
SELECT count(*)::int FROM threads WHERE state NOT IN ('done', 'failed') AND parent_id IS NULL AND project_id = $1;

-- name: CountNeedsYouIn :one
SELECT count(*)::int FROM threads WHERE state = 'needs_you' AND project_id = $1;

-- name: SetProjectCoordinatorMachine :exec
-- A computer chosen or taken for the coordinator ends a stay on the standby.
UPDATE projects SET coordinator_machine = $2, standby_for = '' WHERE id = $1;

-- name: ProjectsHostedOn :many
-- The projects whose coordinator runs on a computer.
SELECT id FROM projects WHERE coordinator_machine = $1 ORDER BY created_at;

-- name: SetProjectCoordinatorStandby :exec
UPDATE projects SET coordinator_standby = $2 WHERE id = $1;

-- name: SetProjectRepository :one
-- A project that has no repository takes one; its list of repositories becomes that one.
UPDATE projects SET repository = sqlc.arg(repository), repos = ARRAY[sqlc.arg(repository)]::text[]
WHERE id = sqlc.arg(id) AND repository = '' RETURNING *;

-- name: ProjectByRepository :one
SELECT id FROM projects WHERE repository = $1;
