// Package eventlog appends stream events with a per-stream seq and fans them out to live subscribers.
// UI state is these events folded in seq order, merged by id; replay and live use the same path.
package eventlog

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/text"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/patient"
	pb "example.com/app/shared/gen/protocolv1"
)

// Stream names.
func ChatStream(project string) string  { return "chat:" + project }
func ThreadStream(thread string) string { return "thread:" + thread }

// SchedulesStream carries a project's schedule.* events.
func SchedulesStream(project string) string { return "schedules:" + project }

const (
	InboxStream = "inbox"
	FleetStream = "fleet"
)

// Log is the event log.
type Log struct {
	pool  patient.Reads
	mu    sync.Mutex
	locks map[string]*sync.Mutex
	smu   sync.RWMutex
	subs  map[string]map[*Sub]struct{}
	// far are the streams someone follows from elsewhere (SetWatched).
	far map[string]bool
	// tap sees every stored event (Tap).
	tap func(ev *pb.StreamEvent)
}

// Sub is one live subscription to a stream. A subscriber that is too slow loses live events, never stored ones:
// Behind fires when one was dropped, and the subscriber reads what it missed from the log.
type Sub struct {
	C      chan *pb.StreamEvent
	Behind chan struct{}
}

// NewSub is a subscription that buffers up to n live events.
func NewSub(n int) *Sub {
	return &Sub{C: make(chan *pb.StreamEvent, n), Behind: make(chan struct{}, 1)}
}

// New returns a log over the pool.
func New(pool *pgxpool.Pool) *Log {
	return &Log{pool: patient.New(pool), locks: map[string]*sync.Mutex{}, subs: map[string]map[*Sub]struct{}{}}
}

func (l *Log) lock(stream string) *sync.Mutex {
	l.mu.Lock()
	defer l.mu.Unlock()
	m := l.locks[stream]
	if m == nil {
		m = &sync.Mutex{}
		l.locks[stream] = m
	}
	return m
}

var (
	jsonOut = protojson.MarshalOptions{}
	jsonIn  = protojson.UnmarshalOptions{DiscardUnknown: true}
)

// KindOf names an event from its body: chat_message -> chat.message, tool_call stays tool_call.
func KindOf(ev *pb.StreamEvent) string {
	m := ev.ProtoReflect()
	fd := m.WhichOneof(m.Descriptor().Oneofs().ByName("body"))
	if fd == nil {
		return "other"
	}
	return kindNames[fd.Name()]
}

var kindNames = map[protoreflect.Name]string{
	"chat_message": "chat.message", "user_message": "user.message", "thread_started": "thread.started",
	"thread_state": "thread.state", "run_placed": "run.placed", "run_moved": "run.moved", "plan": "plan",
	"agent_message": "agent_message", "thought": "thought", "tool_call": "tool_call", "turn_end": "turn_end",
	"session_state": "session_state", "cu_step": "cu_step", "screen": "screen", "approval_requested": "approval.requested",
	"approval_resolved": "approval.resolved", "question": "question", "thread_finished": "thread.finished",
	"output_added": "output.added", "peer_message": "peer_message",
	"brief_posted": "brief.posted", "computer": "computer", "usage": "usage.updated", "login_required": "login.required",
	"host_changed": "coordinator.host_changed", "model_changed": "thread.model_changed", "quiet_line": "quiet_line",
	"decision": "decision", "pull_request_changed": "pr.changed", "schedule_event": "schedule.event", "step": "step", "relay": "relay", "other": "other",
	"thread_origin": "thread.origin", "artifact_changed": "artifact.changed", "artifact_comment": "artifact.comment",
}

// detailsOnly are the kinds shown only in Details, never in the conversation. A model change is a quiet line in the
// conversation (harnesses.md).
var detailsOnly = map[string]bool{"run.placed": true, "run.moved": true, "session_state": true, "usage.updated": true, "computer": true}

// Append stores one event at the stream's next seq and publishes it. Kind and id default from the body.
func (l *Log) Append(ctx context.Context, stream string, ev *pb.StreamEvent) (*pb.StreamEvent, error) {
	evs, err := l.AppendMany(ctx, stream, []*pb.StreamEvent{ev})
	if err != nil {
		return nil, err
	}
	return evs[0], nil
}

// AppendMany stores events in order, all or none, and publishes them. However many events there are it is one
// statement: it moves the stream's head on by their count and writes every row at its seq.
func (l *Log) AppendMany(ctx context.Context, stream string, evs []*pb.StreamEvent) ([]*pb.StreamEvent, error) {
	return l.AppendManyWith(ctx, stream, evs, nil)
}

// AppendManyWith stores events in order and runs also in the same transaction, just before the commit: the events
// and what also writes are stored together or not at all (a run's events and its last dseq). Without also there
// is no transaction to open: the one statement is all or none by itself.
func (l *Log) AppendManyWith(ctx context.Context, stream string, evs []*pb.StreamEvent, also func(q *store.Queries) error) ([]*pb.StreamEvent, error) {
	if len(evs) == 0 && also == nil {
		return evs, nil
	}
	m := l.lock(stream)
	m.Lock()
	defer m.Unlock()
	if also == nil {
		if err := write(ctx, l.pool, stream, evs); err != nil {
			return nil, err
		}
	} else {
		tx, err := l.pool.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return nil, err
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if len(evs) > 0 {
			if err := write(ctx, tx, stream, evs); err != nil {
				return nil, err
			}
		}
		if err := also(store.New(tx)); err != nil {
			return nil, err
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
	}
	for _, ev := range evs {
		l.publish(ev)
	}
	return evs, nil
}

// execer is a pool or a transaction.
type execer interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// appendSQL reserves the next len(ids) seqs of a stream and inserts the rows at them, in the order given. A body
// is marshalled before its seq is known, so the statement writes the seq into it.
const appendSQL = `WITH head AS (
  INSERT INTO stream_heads (stream, seq) VALUES ($1, cardinality($2::text[]))
  ON CONFLICT (stream) DO UPDATE SET seq = stream_heads.seq + cardinality($2::text[])
  RETURNING seq - cardinality($2::text[]) AS base
), rows AS (
  INSERT INTO events (stream, seq, id, kind, ts, body)
  SELECT $1, head.base + t.n, t.id, t.kind, t.ts, jsonb_set(t.body::jsonb, '{seq}', to_jsonb((head.base + t.n)::text))
  FROM head, unnest($2::text[], $3::text[], $4::timestamptz[], $5::text[]) WITH ORDINALITY AS t(id, kind, ts, body, n)
)
SELECT base FROM head`

// marshal is an event's body. Postgres refuses a NUL, which a command may well print, so ev gets the sign for what
// cannot be shown in the place of each.
func marshal(ev *pb.StreamEvent) ([]byte, error) {
	body, err := jsonOut.Marshal(ev)
	if err != nil || !bytes.Contains(body, []byte(`\u0000`)) {
		return body, err
	}
	text.InMessage(ev.ProtoReflect(), func(s string) string { return strings.ReplaceAll(s, "\x00", "\uFFFD") })
	return jsonOut.Marshal(ev)
}

// write fills in each event's defaults and stores the batch on db at the stream's next seqs.
func write(ctx context.Context, db execer, stream string, evs []*pb.StreamEvent) error {
	n := len(evs)
	idsCol, kinds, tss, bodies := make([]string, n), make([]string, n), make([]time.Time, n), make([]string, n)
	for i, ev := range evs {
		ev.Stream = stream
		ev.Seq = 0
		if ev.Kind == "" {
			ev.Kind = KindOf(ev)
		}
		if ev.Visibility == "" {
			ev.Visibility = "chat"
			if detailsOnly[KindOf(ev)] {
				ev.Visibility = "details"
			}
		}
		if ev.Id == "" {
			ev.Id = ids.New("ev")
		}
		if ev.TsMs == 0 {
			ev.TsMs = time.Now().UnixMilli()
		}
		body, err := marshal(ev)
		if err != nil {
			return err
		}
		idsCol[i], kinds[i], tss[i], bodies[i] = ev.Id, ev.Kind, time.UnixMilli(ev.TsMs), string(body)
	}
	var base int64
	if err := db.QueryRow(ctx, appendSQL, stream, idsCol, kinds, tss, bodies).Scan(&base); err != nil {
		return err
	}
	for i, ev := range evs {
		ev.Seq = uint64(base) + uint64(i) + 1
	}
	return nil
}

// Since returns up to limit events after seq.
func (l *Log) Since(ctx context.Context, stream string, seq uint64, limit int) ([]*pb.StreamEvent, error) {
	rows, err := store.New(l.pool).EventsSince(ctx, store.EventsSinceParams{Stream: stream, Seq: int64(seq), Limit: int32(limit)})
	if err != nil {
		return nil, err
	}
	return decode(rows)
}

// Last returns the last n events of the given kinds, oldest first.
func (l *Log) Last(ctx context.Context, stream string, kinds []string, n int) ([]*pb.StreamEvent, error) {
	rows, err := store.New(l.pool).LastEvents(ctx, store.LastEventsParams{Stream: stream, Column2: kinds, Limit: int32(n)})
	if err != nil {
		return nil, err
	}
	return decode(rows)
}

// Pieces are the events of one item of a stream, in order.
func (l *Log) Pieces(ctx context.Context, stream, id string) ([]*pb.StreamEvent, error) {
	rows, err := store.New(l.pool).EventsByID(ctx, store.EventsByIDParams{Stream: stream, ID: id})
	if err != nil {
		return nil, err
	}
	return decode(rows)
}

// Item is the last event of one item of a stream, nil when the stream has none.
func (l *Log) Item(ctx context.Context, stream, id string) (*pb.StreamEvent, error) {
	rows, err := store.New(l.pool).EventsByID(ctx, store.EventsByIDParams{Stream: stream, ID: id})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	evs, err := decode(rows[len(rows)-1:])
	if err != nil {
		return nil, err
	}
	return evs[0], nil
}

// Steps is a page of a thread stream's steps: those after the first after, at most limit.
func (l *Log) Steps(ctx context.Context, stream string, after, limit int) ([]*pb.StreamEvent, error) {
	rows, err := store.New(l.pool).StepEvents(ctx, store.StepEventsParams{Stream: stream, After: int32(after), Lim: int32(limit)})
	if err != nil {
		return nil, err
	}
	return decode(rows)
}

// Head is the stream's last seq.
func (l *Log) Head(ctx context.Context, stream string) (uint64, error) {
	s, err := store.New(l.pool).StreamHead(ctx, stream)
	return uint64(s), err
}

func decode(rows []store.Event) ([]*pb.StreamEvent, error) {
	out := make([]*pb.StreamEvent, 0, len(rows))
	for _, r := range rows {
		ev := &pb.StreamEvent{}
		if err := jsonIn.Unmarshal(r.Body, ev); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, nil
}

// Subscribe registers a subscription for live events of a stream.
func (l *Log) Subscribe(stream string, sub *Sub) {
	l.smu.Lock()
	defer l.smu.Unlock()
	s := l.subs[stream]
	if s == nil {
		s = map[*Sub]struct{}{}
		l.subs[stream] = s
	}
	s[sub] = struct{}{}
}

// Unsubscribe removes a subscription.
func (l *Log) Unsubscribe(stream string, sub *Sub) {
	l.smu.Lock()
	defer l.smu.Unlock()
	delete(l.subs[stream], sub)
}

// Tap has f called with every event the log stores, in the order each stream stored them. It must not block. Set it
// before the log is used.
func (l *Log) Tap(f func(ev *pb.StreamEvent)) { l.tap = f }

// Watched says someone is subscribed to the stream now.
func (l *Log) Watched(stream string) bool {
	l.smu.RLock()
	defer l.smu.RUnlock()
	return len(l.subs[stream]) > 0 || l.far[stream]
}

// SetWatched replaces the streams someone follows from elsewhere: on a computer that holds projects, the streams the
// apps follow through the broker.
func (l *Log) SetWatched(streams []string) {
	far := make(map[string]bool, len(streams))
	for _, s := range streams {
		far[s] = true
	}
	l.smu.Lock()
	defer l.smu.Unlock()
	l.far = far
}

func (l *Log) publish(ev *pb.StreamEvent) {
	if l.tap != nil {
		l.tap(ev)
	}
	l.smu.RLock()
	defer l.smu.RUnlock()
	for sub := range l.subs[ev.Stream] {
		select {
		case sub.C <- ev:
		default:
			// Too slow: the event stays in the log, and the subscriber is told it is behind. Without that, the
			// last events of a burst would wait for the next event on the stream to be noticed.
			select {
			case sub.Behind <- struct{}{}:
			default:
			}
		}
	}
}

// Fold merges events that share an id the way the apps fold a stream: a streamed append adds its text, a tool call
// sets the fields it carries, and any other event with the id replaces the body (a message re-sent with its reactions,
// edit or delete). Events keep the place and time of their id's first event.
func Fold(evs []*pb.StreamEvent) []*pb.StreamEvent {
	var out []*pb.StreamEvent
	at := map[string]int{}
	for _, ev := range evs {
		if i, seen := at[ev.Id]; seen && ev.Id != "" {
			merge(out[i], ev)
			continue
		}
		at[ev.Id] = len(out)
		out = append(out, proto.CloneOf(ev))
	}
	return out
}

// Deleted is a message someone deleted: agents and previews leave it out.
func Deleted(ev *pb.StreamEvent) bool {
	switch b := ev.Body.(type) {
	case *pb.StreamEvent_ChatMessage:
		return b.ChatMessage.GetMarks().GetDeleted()
	case *pb.StreamEvent_UserMessage:
		return b.UserMessage.GetMarks().GetDeleted()
	case *pb.StreamEvent_AgentMessage:
		return b.AgentMessage.GetMarks().GetDeleted()
	}
	return false
}
