package eventlog

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	pb "example.com/app/services/gen/protocolv1"
)

// deadSQL deletes old events that a later whole event of the same id replaced, 5,000 at a time. An id's first event
// stays (the item's place and first time), and an event that carries a turn stays unless the one replacing it
// carries one too, since a replace with no turn keeps the turn before it. A whole event is anything but a tool call
// update or a text append, the same rule as Replay.
const deadSQL = `DELETE FROM events WHERE ctid IN (
  SELECT e.ctid FROM events e WHERE e.ts < $1
    AND EXISTS (SELECT 1 FROM events g WHERE g.stream = e.stream AND g.id = e.id AND g.seq < e.seq)
    AND EXISTS (SELECT 1 FROM events f WHERE f.stream = e.stream AND f.id = e.id AND f.seq > e.seq
      AND NOT (f.body ? 'toolCall' OR coalesce((f.body->'agentMessage'->>'append')::boolean,
        (f.body->'chatMessage'->>'append')::boolean, (f.body->'thought'->>'append')::boolean, false))
      AND (coalesce(f.body->>'turn', '') <> '' OR coalesce(e.body->>'turn', '') = ''))
  LIMIT 5000)`

// runsSQL finds ids with old events that can be joined: an update of the same kind (tool call, or text append of
// one message kind) right after another, neither being the id's first event.
const runsSQL = `SELECT DISTINCT stream, id FROM (
  SELECT stream, id, ts, kind_of AS k,
    lag(kind_of) OVER w AS before, lag(ts) OVER w AS before_ts, row_number() OVER w AS nth
  FROM (
    SELECT stream, id, seq, ts, CASE
      WHEN body ? 'toolCall' THEN 'tool'
      WHEN (body->'agentMessage'->>'append')::boolean THEN 'agent'
      WHEN (body->'chatMessage'->>'append')::boolean THEN 'chat'
      WHEN (body->'thought'->>'append')::boolean THEN 'thought' END AS kind_of
    FROM events
  ) e WINDOW w AS (PARTITION BY stream, id ORDER BY seq)
) x WHERE nth > 2 AND k IS NOT NULL AND k = before AND ts < $1 AND before_ts < $1`

// Compact shrinks what is older than the cutoff without changing what a stream folds to: events a later whole
// event replaced are deleted, and runs of tool call updates and text appends are joined into their last event.
// It returns how many rows it removed.
func (l *Log) Compact(ctx context.Context, cutoff time.Time) (int64, error) {
	var removed int64
	for {
		tag, err := l.pool.Exec(ctx, deadSQL, cutoff)
		if err != nil {
			return removed, err
		}
		removed += tag.RowsAffected()
		if tag.RowsAffected() < 5000 {
			break
		}
	}
	rows, err := l.pool.Query(ctx, runsSQL, cutoff)
	if err != nil {
		return removed, err
	}
	type key struct{ stream, id string }
	keys, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (key, error) {
		var k key
		return k, r.Scan(&k.stream, &k.id)
	})
	if err != nil {
		return removed, err
	}
	for _, k := range keys {
		n, err := l.joinOld(ctx, k.stream, k.id, cutoff)
		if err != nil {
			return removed, err
		}
		removed += n
	}
	return removed, nil
}

// joinOld joins one id's old runs: each joined event is written over the run's last row and the rows before it in
// the run are deleted, all or none.
func (l *Log) joinOld(ctx context.Context, stream, id string, cutoff time.Time) (int64, error) {
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Everything after the id's first event, old or not: a run ends at the first event inside the window.
	rows, err := tx.Query(ctx, `SELECT seq, ts, body FROM events WHERE stream = $1 AND id = $2 ORDER BY seq OFFSET 1 FOR UPDATE`, stream, id)
	if err != nil {
		return 0, err
	}
	type row struct {
		seq int64
		old bool
		ev  *pb.StreamEvent
	}
	var all []row
	for rows.Next() {
		var r row
		var ts time.Time
		var body []byte
		if err := rows.Scan(&r.seq, &ts, &body); err != nil {
			rows.Close()
			return 0, err
		}
		r.old, r.ev = ts.Before(cutoff), &pb.StreamEvent{}
		if err := jsonIn.Unmarshal(body, r.ev); err != nil {
			rows.Close()
			return 0, err
		}
		all = append(all, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	var gone []int64
	for i := 1; i < len(all); i++ {
		prev, next := all[i-1], all[i]
		if !prev.old || !next.old || !join(prev.ev, next.ev) {
			continue
		}
		gone = append(gone, prev.seq)
		body, err := jsonOut.Marshal(next.ev)
		if err != nil {
			return 0, err
		}
		if _, err := tx.Exec(ctx, `UPDATE events SET body = $3 WHERE stream = $1 AND seq = $2`, stream, next.seq, body); err != nil {
			return 0, err
		}
	}
	if len(gone) == 0 {
		return 0, nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM events WHERE stream = $1 AND seq = ANY($2)`, stream, gone); err != nil {
		return 0, err
	}
	return int64(len(gone)), tx.Commit(ctx)
}
