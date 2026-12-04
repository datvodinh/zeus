package eventlog

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
)

// replaySQL reads a window of a stream without the events a later event of the same id replaced whole. Of each
// id it keeps the first event in the window (the item's place and first time), and everything from its last full
// replace on. A tool call and a text append build on what came before, so they never count as a full replace. An
// id whose events do not all carry the same turn is left as it is, because a replace with no turn keeps the turn
// of the event before it.
const replaySQL = `SELECT body FROM (
  SELECT seq, body,
    row_number() OVER (PARTITION BY id ORDER BY seq) AS nth,
    max(seq) FILTER (WHERE whole) OVER (PARTITION BY id) AS last_whole,
    min(turn) OVER (PARTITION BY id) = max(turn) OVER (PARTITION BY id) AS one_turn
  FROM (
    SELECT seq, id, body, coalesce(body->>'turn', '') AS turn,
      NOT (body ? 'toolCall' OR coalesce((body->'agentMessage'->>'append')::boolean,
        (body->'chatMessage'->>'append')::boolean, (body->'thought'->>'append')::boolean, false)) AS whole
    FROM events WHERE stream = $1 AND seq > $2 AND seq <= $3
  ) e
) x WHERE nth = 1 OR last_whole IS NULL OR NOT one_turn OR seq >= last_whole ORDER BY seq`

// Replay returns the events of a stream after seq `after` up to and including `upto`, folded the way the apps
// fold them: what it returns folds to the same state as every stored event in the window would, on top of
// whatever the reader already holds, in far fewer events. Seqs still rise, and the event at `upto` is always there,
// so a reader's cursor ends where the window ends.
func (l *Log) Replay(ctx context.Context, stream string, after, upto uint64) ([]*pb.StreamEvent, error) {
	rows, err := l.pool.Query(ctx, replaySQL, stream, int64(after), int64(upto))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var evs []*pb.StreamEvent
	for rows.Next() {
		var body []byte
		if err := rows.Scan(&body); err != nil {
			return nil, err
		}
		ev := &pb.StreamEvent{}
		if err := jsonIn.Unmarshal(body, ev); err != nil {
			return nil, err
		}
		evs = append(evs, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return joinRuns(evs), nil
}

// joinRuns merges, per id, each run of text appends into one append and each run of tool call updates into one
// update, at the place and seq of the run's last event. The first event of an id is never joined: it holds the
// item's place among the others.
func joinRuns(evs []*pb.StreamEvent) []*pb.StreamEvent {
	out := make([]*pb.StreamEvent, 0, len(evs))
	// last is where an id's latest event sits in out; -1 while that is still the id's first event.
	last := map[string]int{}
	holes := 0
	for _, ev := range evs {
		at, seen := last[ev.Id]
		if !seen {
			last[ev.Id] = -1
			out = append(out, ev)
			continue
		}
		if at >= 0 && join(out[at], ev) {
			out[at] = nil
			holes++
		}
		last[ev.Id] = len(out)
		out = append(out, ev)
	}
	if holes == 0 {
		return out
	}
	kept := out[:0]
	for _, ev := range out {
		if ev != nil {
			kept = append(kept, ev)
		}
	}
	return kept
}

// join folds an earlier update of an item into the next one, when applying the two in order equals applying the
// result. It changes next and reports whether it did.
func join(prev, next *pb.StreamEvent) bool {
	switch b := next.Body.(type) {
	case *pb.StreamEvent_AgentMessage:
		a := prev.GetAgentMessage()
		if a == nil || !a.Append || !b.AgentMessage.Append {
			return false
		}
		b.AgentMessage.Text = a.Text + b.AgentMessage.Text
	case *pb.StreamEvent_ChatMessage:
		a := prev.GetChatMessage()
		if a == nil || !a.Append || !b.ChatMessage.Append {
			return false
		}
		b.ChatMessage.Text = a.Text + b.ChatMessage.Text
	case *pb.StreamEvent_Thought:
		a := prev.GetThought()
		if a == nil || !a.Append || !b.Thought.Append {
			return false
		}
		b.Thought.Text = a.Text + b.Thought.Text
	case *pb.StreamEvent_ToolCall:
		a := prev.GetToolCall()
		if a == nil {
			return false
		}
		joinTool(a, b.ToolCall)
	default:
		return false
	}
	if next.Turn == "" {
		next.Turn = prev.Turn
	}
	if next.Kind == "" {
		next.Kind = prev.Kind
	}
	if prev.TsMs != 0 {
		next.TsMs = prev.TsMs
	}
	return true
}

// joinTool gives b every field it leaves empty from a, the way a tool call update keeps what it does not set.
func joinTool(a, b *pb.ToolCall) {
	if b.Status == "" {
		b.Status = a.Status
	}
	switch {
	case b.Tool == nil:
		b.Tool = a.Tool
	case a.Tool != nil:
		if b.Tool.Category == "" {
			b.Tool.Category = a.Tool.Category
		}
		if b.Tool.Title == "" {
			b.Tool.Title = a.Tool.Title
		}
		if b.Tool.Native == "" {
			b.Tool.Native = a.Tool.Native
		}
		if b.Tool.InputJson == "" {
			b.Tool.InputJson = a.Tool.InputJson
		}
	}
	if len(b.Content) == 0 {
		b.Content = a.Content
	}
	if b.Output == "" {
		b.Output = a.Output
	}
	if b.ExitCode == 0 {
		b.ExitCode = a.ExitCode
	}
}
