-- +goose Up
-- Project memory as entries: typed, versioned, with who wrote them and from which thread. Workers propose, the
-- coordinator curates, the person overrides. project_id NULL is workspace memory (every project).
CREATE TABLE memory_entries (
  id             text PRIMARY KEY,
  project_id     text REFERENCES projects(id) ON DELETE CASCADE,
  env            text NOT NULL DEFAULT '',
  kind           text NOT NULL,
  subject        text NOT NULL,
  body           text NOT NULL,
  pinned         boolean NOT NULL DEFAULT false,
  -- proposed | active | rejected | superseded
  status         text NOT NULL DEFAULT 'active',
  version        int NOT NULL DEFAULT 1,
  supersedes     text NOT NULL DEFAULT '',
  superseded_by  text NOT NULL DEFAULT '',
  -- who wrote this version: human | coordinator | thread
  actor          text NOT NULL,
  -- principal | coordinator | peer
  trust          text NOT NULL,
  thread_id      text NOT NULL DEFAULT '',
  cite           text NOT NULL DEFAULT '',
  expires_at     timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX memory_entries_project ON memory_entries(project_id, status, updated_at DESC);

-- Earlier versions of an entry, kept when it is edited in place.
CREATE TABLE memory_versions (
  entry_id    text NOT NULL REFERENCES memory_entries(id) ON DELETE CASCADE,
  version     int NOT NULL,
  body        text NOT NULL,
  actor       text NOT NULL,
  updated_at  timestamptz NOT NULL,
  PRIMARY KEY (entry_id, version)
);

-- The old memory files become one fact per file, subject = the file name without .md.
INSERT INTO memory_entries (id, project_id, kind, subject, body, actor, trust)
SELECT 'mem_' || substr(md5(p.id || ':' || f.key), 1, 20), p.id, 'fact', regexp_replace(f.key, '\.md$', ''), f.value,
       'coordinator', 'coordinator'
FROM projects p, jsonb_each_text(p.memory) AS f(key, value)
WHERE p.memory <> '{}'::jsonb;

-- +goose Down
DROP TABLE memory_versions, memory_entries;
