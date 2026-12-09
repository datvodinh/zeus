-- +goose Up
-- One environment (contract v1.56): a name kept in several environments keeps its dev copy (else staging); each other
-- copy gets the environment as a suffix (STRIPE_KEY_PROD), so no value is lost. sealed_as is the name a value was
-- sealed under; the broker reseals each one under its new name once, on start, and clears it.
ALTER TABLE machines DROP COLUMN env;
ALTER TABLE setup_codes DROP COLUMN env;
ALTER TABLE projects DROP COLUMN env;
UPDATE projects SET session_visibility = 'project' WHERE session_visibility NOT IN ('tree', 'project');
ALTER TABLE projects ALTER COLUMN session_visibility SET DEFAULT 'project';
ALTER TABLE memory_entries DROP COLUMN env;
-- Settings keep what Dev had: its agent mode, its "messages from threads" and its "only listed hosts".
UPDATE settings SET value = (value - 'envDefaults' - 'envInbound' - 'approveProdWith')
  || jsonb_strip_nulls(jsonb_build_object('agentMode', value->'envDefaults'->>'dev', 'inbound', value->'envInbound'->>'dev'))
WHERE key = 'workspace';
UPDATE settings SET value = jsonb_set(value, '{network}',
  ((value->'network') - 'listedOnly') || CASE WHEN value->'network'->'listedOnly'->>'dev' = 'true'
    THEN '{"onlyListedHosts": true}'::jsonb ELSE '{}'::jsonb END)
WHERE key = 'workspace' AND value->'network' ? 'listedOnly';
-- A saved rule keeps applying only if it applied to Dev; it loses its environments.
UPDATE settings SET value = COALESCE((SELECT jsonb_agg(r - 'env') FROM jsonb_array_elements(value) r
  WHERE jsonb_typeof(r->'env') IS DISTINCT FROM 'array' OR jsonb_array_length(r->'env') = 0 OR r->'env' ? 'dev'), '[]'::jsonb)
WHERE key = 'policy.saved' AND jsonb_typeof(value) = 'array';
UPDATE approvals SET pattern = substr(pattern, strpos(pattern, '|') + 1) WHERE pattern ~ '^(dev|staging|prod)?\|[^|]*\|';

ALTER TABLE credential_values DROP CONSTRAINT credential_values_kind_name_env_fkey;
ALTER TABLE credentials ADD COLUMN sealed_as text NOT NULL DEFAULT '';
ALTER TABLE credential_values ADD COLUMN sealed_as text NOT NULL DEFAULT '';
UPDATE credentials SET sealed_as = kind || '/' || name || '/' || env;
UPDATE credential_values SET sealed_as = kind || '/' || name || '/' || env || '/' || key;
CREATE TEMP TABLE env_renames ON COMMIT DROP AS
SELECT kind, name, env, name || '_' || upper(env) AS new_name FROM (
  SELECT kind, name, env, row_number() OVER (
    PARTITION BY kind, name ORDER BY CASE env WHEN 'dev' THEN 0 WHEN '' THEN 0 WHEN 'staging' THEN 1 ELSE 2 END
  ) AS n FROM credentials
) ranked WHERE n > 1;
UPDATE credentials c SET name = r.new_name FROM env_renames r WHERE c.kind = r.kind AND c.name = r.name AND c.env = r.env;
UPDATE credential_values v SET name = r.new_name FROM env_renames r WHERE v.kind = r.kind AND v.name = r.name AND v.env = r.env;
UPDATE leases l SET name = r.new_name FROM env_renames r WHERE l.kind = r.kind AND l.name = r.name AND l.env = r.env;
ALTER TABLE credential_values DROP CONSTRAINT credential_values_pkey;
ALTER TABLE credentials DROP CONSTRAINT credentials_pkey;
ALTER TABLE credentials DROP COLUMN env;
ALTER TABLE credential_values DROP COLUMN env;
ALTER TABLE credentials ADD PRIMARY KEY (kind, name);
ALTER TABLE credential_values ADD PRIMARY KEY (kind, name, key);
ALTER TABLE credential_values ADD FOREIGN KEY (kind, name) REFERENCES credentials (kind, name) ON DELETE CASCADE;
DROP INDEX leases_live;
ALTER TABLE leases DROP COLUMN env;
CREATE INDEX leases_live ON leases(kind, name) WHERE revoked_at IS NULL;

-- +goose Down
-- Everything comes back as dev. A value resealed under its new name stays sealed under it.
DROP INDEX leases_live;
ALTER TABLE leases ADD COLUMN env text NOT NULL DEFAULT 'dev';
CREATE INDEX leases_live ON leases(kind, name, env) WHERE revoked_at IS NULL;
ALTER TABLE credential_values DROP CONSTRAINT credential_values_kind_name_fkey;
ALTER TABLE credential_values DROP CONSTRAINT credential_values_pkey;
ALTER TABLE credentials DROP CONSTRAINT credentials_pkey;
ALTER TABLE credentials ADD COLUMN env text NOT NULL DEFAULT '';
UPDATE credentials SET env = 'dev' WHERE kind <> 'github_token';
ALTER TABLE credential_values ADD COLUMN env text NOT NULL DEFAULT 'dev';
ALTER TABLE credentials ADD PRIMARY KEY (kind, name, env);
ALTER TABLE credential_values ADD PRIMARY KEY (kind, name, env, key);
ALTER TABLE credential_values ADD FOREIGN KEY (kind, name, env) REFERENCES credentials (kind, name, env) ON DELETE CASCADE;
ALTER TABLE credential_values DROP COLUMN sealed_as;
ALTER TABLE credentials DROP COLUMN sealed_as;
ALTER TABLE memory_entries ADD COLUMN env text NOT NULL DEFAULT '';
ALTER TABLE projects ALTER COLUMN session_visibility SET DEFAULT 'env';
ALTER TABLE projects ADD COLUMN env text NOT NULL DEFAULT 'dev';
ALTER TABLE setup_codes ADD COLUMN env text NOT NULL DEFAULT 'dev';
ALTER TABLE machines ADD COLUMN env text NOT NULL DEFAULT 'dev';
