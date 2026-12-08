-- name: SetScheduleFile :exec
UPDATE schedules SET path = $2, mirrored = $3 WHERE id = $1;

-- name: SetPolicyFrom :exec
UPDATE projects SET policy_from = $2 WHERE id = $1;
