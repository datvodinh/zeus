-- +goose Up
-- The line of a thread was the first piece of what its agent said last, often a word or two of it. It is the first line.
UPDATE threads t SET latest = CASE WHEN length(said.line) > 140 THEN left(said.line, 139) || '…' ELSE said.line END
FROM threads o
CROSS JOIN LATERAL (
  SELECT e.id, e.seq FROM events e WHERE e.stream = 'thread:' || o.id AND e.kind = 'agent_message'
    AND NOT coalesce((e.body->'agentMessage'->>'append')::boolean, false) ORDER BY e.seq DESC LIMIT 1) AS began
CROSS JOIN LATERAL (
  SELECT btrim(string_agg(e.body->'agentMessage'->>'text', '' ORDER BY e.seq), E' \t\r\n') AS words FROM events e
  WHERE e.stream = 'thread:' || o.id AND e.id = began.id AND e.seq >= began.seq) AS message
CROSS JOIN LATERAL (SELECT btrim(regexp_replace(split_part(message.words, E'\n', 1), '\s+', ' ', 'g')) AS line) AS said
WHERE o.id = t.id AND NOT t.in_turn AND t.latest <> '' AND starts_with(message.words, t.latest) AND t.latest <> said.line;

-- +goose Down
SELECT 1;
