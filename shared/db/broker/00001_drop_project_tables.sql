-- The broker holds no project (project-host-resilience D4): its project tables and its copy of every project
-- stream's events go. Only the broker runs this set; a computer's records keep every table. The broker reaches here
-- only once none of these tables holds a project (db.RefuseHeld), so nothing of a project is lost.
-- +goose Up
DELETE FROM events WHERE stream LIKE 'chat:%' OR stream LIKE 'files:%' OR stream LIKE 'schedules:%' OR stream LIKE 'thread:%';
DELETE FROM stream_heads WHERE stream LIKE 'chat:%' OR stream LIKE 'files:%' OR stream LIKE 'schedules:%' OR stream LIKE 'thread:%';
DROP TABLE IF EXISTS capability_calls, checkpoints, held_inputs, runs, project_takes, questions, approvals,
  pull_request_streams, pull_requests, file_uploads, project_file_versions, project_files, memory_versions,
  memory_entries, project_outbox, peer_messages, conversations, schedule_runs, schedules, wakes, coordinator_state,
  state_changes, threads, projects CASCADE;

-- +goose Down
-- The tables come back empty: what they held was carried to the computers before the drop.
SELECT 'the project tables are not made again: restore the database from before the drop';
