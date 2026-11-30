package eventlog

import (
	"context"
	"reflect"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
)

// crowdedSQL finds ids with more than two events older than the cutoff: a first one, a last one, and something
// between them that compaction can take out.
const crowdedSQL = `SELECT stream, id FROM events WHERE ts < $1 GROUP BY stream, id HAVING count(*) > 2`

// Compact shrinks what is older than the cutoff without changing what a stream folds to. Of each id it keeps the
// first event (the item's place and first time) and writes everything the id's old events fold to over the last of
// them, as a whole event; the old events between the two are deleted. A reader that holds the stream up to any
// seq still ends with the same state: before the last old event it gets the whole item, after it nothing changed.
// An id whose old events are of more than one kind is not touched. It returns how many rows it removed.
func (l *Log) Compact(ctx context.Context, cutoff time.Time) (int64, error) {
	rows, err := l.pool.Query(ctx, crowdedSQL, cutoff)
	if err != nil {
		return 0, err
	}
	type key struct{ stream, id string }
	keys, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (key, error) {
		var k key
		return k, r.Scan(&k.stream, &k.id)
	})
	if err != nil {
		return 0, err
	}
	var removed int64
	for _, k := range keys {
		n, err := l.compactItem(ctx, k.stream, k.id, cutoff)
		if err != nil {
			return removed, err
		}
		removed += n
	}
	return removed, nil
}

// compactItem folds one id's old events into the last of them, all or none.
func (l *Log) compactItem(ctx context.Context, stream, id string, cutoff time.Time) (int64, error) {
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `SELECT seq, body FROM events WHERE stream = $1 AND id = $2 AND ts < $3 ORDER BY seq FOR UPDATE`, stream, id, cutoff)
	if err != nil {
		return 0, err
	}
	var seqs []int64
	var evs []*pb.StreamEvent
	for rows.Next() {
		var seq int64
		var body []byte
		if err := rows.Scan(&seq, &body); err != nil {
			rows.Close()
			return 0, err
		}
		ev := &pb.StreamEvent{}
		if err := jsonIn.Unmarshal(body, ev); err != nil {
			rows.Close()
			return 0, err
		}
		seqs, evs = append(seqs, seq), append(evs, ev)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(evs) < 3 {
		return 0, nil
	}
	// An item whose events are not all of one kind is left as it is. A tool call written over the last event only
	// sets the fields it carries, so after a change of kind and back it would take up fields from the first event
	// that the change in between had wiped.
	for _, ev := range evs[1:] {
		if reflect.TypeOf(ev.Body) != reflect.TypeOf(evs[0].Body) {
			return 0, nil
		}
	}
	item := proto.Clone(evs[0]).(*pb.StreamEvent)
	for _, ev := range evs[1:] {
		merge(item, ev)
	}
	// The item is written whole over the last old event. Its text must not be an append: a reader that already
	// holds part of it would add the whole text to that part.
	last := evs[len(evs)-1]
	last.Body, last.Kind, last.Turn = item.Body, item.Kind, item.Turn
	switch b := last.Body.(type) {
	case *pb.StreamEvent_AgentMessage:
		b.AgentMessage.Append = false
	case *pb.StreamEvent_ChatMessage:
		b.ChatMessage.Append = false
	case *pb.StreamEvent_Thought:
		b.Thought.Append = false
	}
	body, err := jsonOut.Marshal(last)
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE events SET body = $3 WHERE stream = $1 AND seq = $2`, stream, seqs[len(seqs)-1], body); err != nil {
		return 0, err
	}
	between := seqs[1 : len(seqs)-1]
	if _, err := tx.Exec(ctx, `DELETE FROM events WHERE stream = $1 AND seq = ANY($2)`, stream, between); err != nil {
		return 0, err
	}
	return int64(len(between)), tx.Commit(ctx)
}

// merge folds a later event of an item into the item, exactly as the apps do (crates/client-core/src/fold.rs): a
// text append adds its text, a tool call update sets the fields it carries, anything else replaces the body.
func merge(old, ev *pb.StreamEvent) {
	whole := func() { old.Body = proto.Clone(ev).(*pb.StreamEvent).Body }
	switch b := ev.Body.(type) {
	case *pb.StreamEvent_ChatMessage:
		if a := old.GetChatMessage(); a != nil && b.ChatMessage.Append {
			a.Text += b.ChatMessage.Text
		} else {
			whole()
		}
	case *pb.StreamEvent_AgentMessage:
		if a := old.GetAgentMessage(); a != nil && b.AgentMessage.Append {
			a.Text += b.AgentMessage.Text
		} else {
			whole()
		}
	case *pb.StreamEvent_Thought:
		if a := old.GetThought(); a != nil && b.Thought.Append {
			a.Text += b.Thought.Text
		} else {
			whole()
		}
	case *pb.StreamEvent_ToolCall:
		if a := old.GetToolCall(); a != nil {
			next := proto.Clone(b.ToolCall).(*pb.ToolCall)
			joinTool(a, next)
			old.Body = &pb.StreamEvent_ToolCall{ToolCall: next}
		} else {
			whole()
		}
	default:
		whole()
	}
	if ev.Kind != "" {
		old.Kind = ev.Kind
	}
	if ev.Turn != "" {
		old.Turn = ev.Turn
	}
}
