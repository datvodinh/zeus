-- +goose Up
-- Settings without a place in the apps go where they still show: the model of new threads becomes its agent's, and a
-- computer's labels end its description. What agents did without asking is the agent mode's alone. Who had nobody
-- to step in for the agent that runs their projects keeps nobody.
INSERT INTO settings (key, value) VALUES ('agents', '[]') ON CONFLICT (key) DO UPDATE SET value = '[]'
  WHERE jsonb_typeof(settings.value) <> 'array';
UPDATE settings SET value = (SELECT COALESCE(jsonb_agg(a - 'autoTests' - 'autoEdits' - 'autoPackages' ORDER BY n), '[]')
  FROM jsonb_array_elements(value) WITH ORDINALITY e(a, n))
WHERE key = 'agents';
WITH chosen AS (
  SELECT value->>'defaultWorkerModel' AS model, COALESCE((value->>'maxParallelPerSubscription')::int, 3) AS most,
    CASE WHEN value->>'defaultWorkerModel' ~ '/' THEN 'opencode'
      WHEN value->>'defaultWorkerModel' ~ '^(gpt|codex|o[0-9])' THEN 'codex'
      WHEN value->>'defaultWorkerModel' ~ '^gemini' THEN 'gemini-cli'
      WHEN value->>'defaultWorkerModel' ~ '^grok' THEN 'grok-build'
      ELSE 'claude-code' END AS harness
  FROM settings WHERE key = 'workspace' AND COALESCE(value->>'defaultWorkerModel', '') <> ''
)
UPDATE settings s SET value = CASE
  WHEN EXISTS (SELECT 1 FROM jsonb_array_elements(s.value) a WHERE a->>'harness' = c.harness) THEN
    (SELECT jsonb_agg(CASE WHEN a->>'harness' = c.harness AND COALESCE(a->>'model', '') = ''
      THEN a || jsonb_build_object('model', c.model) ELSE a END ORDER BY n)
     FROM jsonb_array_elements(s.value) WITH ORDINALITY e(a, n))
  ELSE s.value || jsonb_build_array(jsonb_build_object('id', 'ag_' || substr(md5(random()::text), 1, 16),
    'harness', c.harness, 'model', c.model, 'maxParallel', c.most)) END
FROM chosen c WHERE s.key = 'agents';
UPDATE settings SET value = (value - 'defaultWorkerModel') || CASE
  WHEN jsonb_typeof(value->'coordinatorHosts') = 'array' AND jsonb_array_length(value->'coordinatorHosts') = 1
  THEN '{"coordinatorAlone": true}'::jsonb ELSE '{}' END
WHERE key = 'workspace';
UPDATE machines SET facts = (facts - 'labels') || jsonb_build_object('description', left(concat_ws('; ',
  NULLIF(facts->>'description', ''), (SELECT string_agg(l, ', ') FROM jsonb_array_elements_text(facts->'labels') l)), 500))
WHERE jsonb_typeof(facts->'labels') = 'array' AND jsonb_array_length(facts->'labels') > 0;
UPDATE machines SET facts = facts - 'labels' WHERE facts ? 'labels';

-- +goose Down
-- Nothing to put back: the model is on its agent, and the labels are in the description.
SELECT 1;
