// Package kept is what the broker keeps of the shared streams (the Inbox, the list of projects) for the projects on
// their computers: the latest event of each item, with the seq the broker gave it, and how far it read each
// computer's own stream. Both are stored, so a broker restart loses no card while its computer is off.
package kept

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/shared/gen/protocolv1"
)

// Row is one kept event: the latest of its item on its stream, said by machine ("" for the broker itself).
type Row struct {
	Stream, Machine string
	Event           *pb.StreamEvent
}

// Mark is how far the broker read one computer's own stream.
type Mark struct{ Machine, Stream string }

// Store is where kept events and marks live between starts.
type Store interface {
	Load(ctx context.Context) ([]Row, map[Mark]uint64, error)
	// Keep replaces its item's row with r, unless the row holds a newer seq; with mark set it moves that mark to
	// seq in the same write.
	Keep(ctx context.Context, r Row, mark *Mark, seq uint64) error
	// SetMark sets a mark, lower too: the computer's records are not the ones read before.
	SetMark(ctx context.Context, m Mark, seq uint64) error
	Drop(ctx context.Context, stream, item string) error
}

// Log is the kept events in memory, written through to a Store. It is not safe for use by several goroutines:
// its caller holds one lock around it.
type Log struct {
	store Store
	kept  map[string]map[string]Row
	marks map[Mark]uint64
	// Failed is told when the store refuses a write; what is in memory stays.
	Failed func(err error)
	// Midnight is when today began for you, in ms: what a key has cost before is not of today.
	Midnight func() int64
}

// New is an empty log on store; Load fills it.
func New(store Store) *Log {
	return &Log{store: store, kept: map[string]map[string]Row{}, marks: map[Mark]uint64{}, Failed: func(error) {}, Midnight: func() int64 { return 0 }}
}

// Load reads what the store keeps.
func (l *Log) Load(ctx context.Context) error {
	rows, marks, err := l.store.Load(ctx)
	if err != nil {
		return err
	}
	for _, r := range rows {
		l.put(r)
	}
	maps.Copy(l.marks, marks)
	return nil
}

func (l *Log) put(r Row) bool {
	items := l.kept[r.Stream]
	if items == nil {
		items = map[string]Row{}
		l.kept[r.Stream] = items
	}
	if items[r.item()].Event.GetSeq() > r.Event.Seq {
		return false
	}
	items[r.item()] = r
	return true
}

// Mark is how far the broker read a computer's own stream.
func (l *Log) Mark(machine, stream string) uint64 { return l.marks[Mark{machine, stream}] }

// SetMark sets how far the broker read a computer's own stream.
func (l *Log) SetMark(ctx context.Context, machine, stream string, seq uint64) {
	m := Mark{machine, stream}
	if l.marks[m] == seq {
		return
	}
	l.marks[m] = seq
	l.fail(l.store.SetMark(ctx, m, seq))
}

// Keep keeps ev, which the broker placed on stream, as its item's latest. origin is its seq in machine's own
// stream, which the mark moves to; 0 for what the broker says itself.
func (l *Log) Keep(ctx context.Context, stream, machine string, ev *pb.StreamEvent, origin uint64) {
	r := Row{Stream: stream, Machine: machine, Event: proto.Clone(ev).(*pb.StreamEvent)}
	if !l.put(r) {
		if origin != 0 {
			l.SetMark(ctx, machine, stream, max(l.Mark(machine, stream), origin))
		}
		return
	}
	var mark *Mark
	if origin != 0 {
		mark = &Mark{machine, stream}
		l.marks[*mark] = max(l.marks[*mark], origin)
	}
	l.fail(l.store.Keep(ctx, r, mark, origin))
}

// Between are the kept events of a stream after seq `after` up to `upto`, in seq order, as the apps have them.
func (l *Log) Between(stream string, after, upto uint64) []*pb.StreamEvent {
	latest := map[string]Row{}
	for _, r := range l.kept[stream] {
		if r.Event.Seq > latest[r.Event.Id].Event.GetSeq() {
			latest[r.Event.Id] = r
		}
	}
	var out []*pb.StreamEvent
	for _, r := range latest {
		if r.Event.Seq > after && r.Event.Seq <= upto {
			out = append(out, l.Shown(r))
		}
	}
	slices.SortFunc(out, func(a, b *pb.StreamEvent) int { return cmp.Compare(a.Seq, b.Seq) })
	return out
}

// DropWhere removes every kept event drop picks.
func (l *Log) DropWhere(ctx context.Context, drop func(*pb.StreamEvent) bool) {
	for stream, items := range l.kept {
		for item, r := range items {
			if drop(r.Event) {
				delete(items, item)
				l.fail(l.store.Drop(ctx, stream, item))
			}
		}
	}
}

func (l *Log) fail(err error) {
	if err != nil {
		l.Failed(err)
	}
}
