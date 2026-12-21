-- +goose Up
-- A project asks before it uses a machine: projects.machines holds the machines it may always use, by
-- id. It was a list of names no app wrote, where empty meant every machine. Each project keeps the machines its
-- threads have run on, so nothing that works today starts to ask.
UPDATE projects p SET machines = COALESCE((
  SELECT array_agg(DISTINCT r.machine_id) FROM runs r JOIN threads t ON t.id = r.thread_id
  WHERE t.project_id = p.id AND r.machine_id IS NOT NULL AND r.machine_id <> ''), '{}');

-- +goose Down
UPDATE projects SET machines = '{}';
