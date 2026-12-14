-- +goose Up
-- One kind (contract v1.77; secrets.md, Kinds): each env var, secret, SSH key and login becomes a plain connection
-- of one value. A taken name gets the old kind as a suffix. sealed_as is what each value was sealed under: the
-- broker reseals it once, on start.
CREATE TEMP TABLE one_kind AS
SELECT kind, name, new_name,
  left(regexp_replace(upper(regexp_replace(name, '[^A-Za-z0-9]', '_', 'g')), '^([0-9])', '_\1'), 64) AS key,
  CASE WHEN sealed_as <> '' THEN sealed_as ELSE kind || '/' || name END AS sealed_by
FROM (
  SELECT o.kind, o.name, o.sealed_as,
    CASE WHEN EXISTS (SELECT 1 FROM credentials c WHERE c.kind = 'connection' AND c.name = o.name)
      OR row_number() OVER (PARTITION BY o.name ORDER BY array_position(ARRAY['env_var', 'secret', 'ssh_key', 'login'], o.kind)) > 1
    THEN o.name || '_' || upper(o.kind) ELSE o.name END AS new_name
  FROM credentials o WHERE o.kind IN ('env_var', 'secret', 'ssh_key', 'login')
) moved;

UPDATE leases l SET kind = 'connection', name = m.new_name FROM one_kind m WHERE l.kind = m.kind AND l.name = m.name;
UPDATE credentials c SET kind = 'connection', name = m.new_name, plain = true, sealed_as = m.sealed_by,
  description = 'Moved from ' || replace(m.kind, '_', ' ') || ' ' || m.name || ': say what it is for and where it is used'
FROM one_kind m WHERE c.kind = m.kind AND c.name = m.name;
INSERT INTO credential_values (kind, name, key, value_sealed, hint, sealed_as)
SELECT 'connection', m.new_name, m.key, c.value_sealed, c.hint, m.sealed_by
FROM one_kind m JOIN credentials c ON c.kind = 'connection' AND c.name = m.new_name;

DROP TABLE one_kind;
ALTER TABLE credentials DROP COLUMN agents, DROP COLUMN lease_s;

-- +goose Down
-- The scopes come back empty; what was moved stays a connection.
ALTER TABLE credentials ADD COLUMN agents text[] NOT NULL DEFAULT '{}', ADD COLUMN lease_s int NOT NULL DEFAULT 3600;
