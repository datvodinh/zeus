package kept

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

// memory is a Store in memory that does what Postgres does: a row is replaced only by a newer seq.
type memory struct {
	rows  map[[2]string]Row
	marks map[Mark]uint64
}

func newMemory() *memory { return &memory{rows: map[[2]string]Row{}, marks: map[Mark]uint64{}} }

func (m *memory) Load(context.Context) ([]Row, map[Mark]uint64, error) {
	var out []Row
	for _, r := range m.rows {
		out = append(out, Row{Stream: r.Stream, Machine: r.Machine, Event: proto.Clone(r.Event).(*pb.StreamEvent)})
	}
	return out, maps.Clone(m.marks), nil
}

func (m *memory) Keep(_ context.Context, r Row, mark *Mark, seq uint64) error {
	key := [2]string{r.Stream, r.Event.Id}
	if was, has := m.rows[key]; !has || was.Event.Seq < r.Event.Seq {
		m.rows[key] = Row{Stream: r.Stream, Machine: r.Machine, Event: proto.Clone(r.Event).(*pb.StreamEvent)}
	}
	if mark != nil {
		m.marks[*mark] = max(m.marks[*mark], seq)
	}
	return nil
}

func (m *memory) SetMark(_ context.Context, k Mark, seq uint64) error {
	m.marks[k] = seq
	return nil
}

func (m *memory) Drop(_ context.Context, stream, item string) error {
	delete(m.rows, [2]string{stream, item})
	return nil
}

// Bug: kept in memory only, an away project's Inbox cards were not shown after a broker restart (H6).
// Property: whatever order events, restarts, drops and re-reads come in, the kept stream holds exactly the latest
// event of each item, in seq order, and a computer's mark is the furthest of its stream the broker took.
func TestKeptHoldsTheLatestOfEachItem(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		ctx := context.Background()
		store := newMemory()
		l := New(store)
		latest := map[string]*pb.StreamEvent{}
		mark := map[string]uint64{}
		used := map[uint64]bool{}
		items := []string{"ap:a1", "ap:a2", "p:p1", "q:q1"}
		machines := []string{"linux", "mac"}
		for i := range rapid.IntRange(1, 60).Draw(rt, "steps") {
			switch rapid.IntRange(0, 9).Draw(rt, fmt.Sprintf("op %d", i)) {
			case 0:
				l = New(store)
				if err := l.Load(ctx); err != nil {
					rt.Fatal(err)
				}
			case 1:
				item := rapid.SampledFrom(items).Draw(rt, "drop")
				l.DropWhere(ctx, func(ev *pb.StreamEvent) bool { return ev.Id == item })
				delete(latest, item)
			default:
				// A seq the broker's log gave; a re-read of the same item comes with a new one.
				seq := rapid.Uint64Range(1, 200).Filter(func(s uint64) bool { return !used[s] }).Draw(rt, "seq")
				used[seq] = true
				item := rapid.SampledFrom(items).Draw(rt, "item")
				machine := rapid.SampledFrom(machines).Draw(rt, "machine")
				origin := rapid.Uint64Range(0, 50).Draw(rt, "origin")
				ev := &pb.StreamEvent{Id: item, Seq: seq, Kind: fmt.Sprintf("from %s at %d", machine, origin)}
				l.Keep(ctx, "inbox", machine, ev, origin)
				if was := latest[item]; was == nil || was.Seq < seq {
					latest[item] = ev
				}
				if origin != 0 {
					mark[machine] = max(mark[machine], origin)
				}
			}
			check(rt, l, latest, mark, machines)
			again := New(store)
			if err := again.Load(ctx); err != nil {
				rt.Fatal(err)
			}
			check(rt, again, latest, mark, machines)
		}
	})
}

func check(rt *rapid.T, l *Log, latest map[string]*pb.StreamEvent, mark map[string]uint64, machines []string) {
	want := make([]*pb.StreamEvent, 0, len(latest))
	for _, ev := range latest {
		want = append(want, ev)
	}
	slices.SortFunc(want, func(a, b *pb.StreamEvent) int { return int(a.Seq) - int(b.Seq) })
	got := l.Between("inbox", 0, 1<<40)
	if len(got) != len(want) {
		rt.Fatalf("kept %d events, want %d", len(got), len(want))
	}
	for i := range want {
		if !proto.Equal(got[i], want[i]) {
			rt.Fatalf("kept[%d] = %v, want %v", i, got[i], want[i])
		}
	}
	for _, m := range machines {
		if l.Mark(m, "inbox") != mark[m] {
			rt.Fatalf("mark of %s = %d, want %d", m, l.Mark(m, "inbox"), mark[m])
		}
	}
	if n := len(l.Between("projects", 0, 1<<40)); n != 0 {
		rt.Fatalf("%d events on a stream nothing was kept on", n)
	}
}
