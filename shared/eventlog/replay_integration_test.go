//go:build integration

package eventlog

import (
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

// history is one stream that has every way an item changes: appends, a whole replace, tool updates, a change of
// body, and an item of one event.
func history() []*pb.StreamEvent {
	edited := chat("c", "edited", false)
	edited.GetChatMessage().Marks = &pb.MessageMarks{EditedMs: 5}
	turn := func(ev *pb.StreamEvent, turn string) *pb.StreamEvent {
		ev.Turn = turn
		return ev
	}
	return []*pb.StreamEvent{
		agent("a", "Hel", false),
		chat("c", "first", false),
		agent("a", "lo", true),
		tool("k", &pb.ToolCall{Status: "pending", Tool: &pb.ToolInfo{Title: "ls", Category: "shell"}}),
		agent("a", " wor", true),
		tool("k", &pb.ToolCall{Status: "running"}),
		edited,
		thought("t", "th", false),
		tool("k", &pb.ToolCall{Output: "files"}),
		agent("a", "ld", true),
		thought("t", "ink", true),
		tool("k", &pb.ToolCall{Status: "done", ExitCode: 1}),
		chat("single", "once", false),
		chat("c", "!", true),
		agent("x", "was an agent message", false),
		chat("x", "became a chat message", false),
		chat("x", " and grew", true),
		// Replaced whole across turns, the last time with no turn of its own.
		turn(agent("u", "one", false), "t1"),
		turn(agent("u", "two", false), "t2"),
		agent("u", "three", false),
		// Begins as an append.
		agent("ap", "x", true),
		agent("ap", "y", true),
		agent("ap", "z", true),
		// Ends as a tool call but was a message on the way.
		tool("z", &pb.ToolCall{Status: "running", Output: "o"}),
		chat("z", "text", false),
		tool("z", &pb.ToolCall{Status: "done"}),
	}
}

func keep(t *testing.T, l *Log, stream string, evs []*pb.StreamEvent, ts int64) {
	t.Helper()
	for _, ev := range evs {
		ev.TsMs = ts
	}
	if _, err := l.AppendMany(bg, stream, evs); err != nil {
		t.Fatal(err)
	}
}

// sameItems compares what two lists of events fold to, body by body.
func sameItems(t *testing.T, what string, got, want []*pb.StreamEvent) {
	t.Helper()
	g, w := applyAll(got), applyAll(want)
	if len(g) != len(w) {
		t.Fatalf("%s: %d items, want %d", what, len(g), len(w))
	}
	for id, item := range w {
		other := g[id]
		if other == nil {
			t.Fatalf("%s: item %s is gone", what, id)
		}
		a, b := proto.Clone(item).(*pb.StreamEvent), proto.Clone(other).(*pb.StreamEvent)
		a.Seq, b.Seq = 0, 0
		// Whether the text came as an append is how it arrived, not what the item is.
		for _, ev := range []*pb.StreamEvent{a, b} {
			if m := ev.GetAgentMessage(); m != nil {
				m.Append = false
			}
			if m := ev.GetChatMessage(); m != nil {
				m.Append = false
			}
			if m := ev.GetThought(); m != nil {
				m.Append = false
			}
		}
		if !proto.Equal(a, b) {
			t.Errorf("%s: item %s folds to\n%v\nwant\n%v", what, id, b, a)
		}
	}
}

func TestReplayFoldsToTheSameStateAsEveryStoredEventInFewerEvents(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	keep(t, l, "s", history(), 1000)
	all, err := l.Since(bg, "s", 0, 1000)
	if err != nil {
		t.Fatal(err)
	}
	head := uint64(len(all))
	got, err := l.Replay(bg, "s", 0, head)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) >= len(all) {
		t.Fatalf("replay returned %d events of %d", len(got), len(all))
	}
	var last uint64
	for _, ev := range got {
		if ev.Seq <= last {
			t.Fatalf("seq %d after %d", ev.Seq, last)
		}
		last = ev.Seq
	}
	if last != head {
		t.Fatalf("replay ends at %d, want the window's end %d", last, head)
	}
	sameItems(t, "the whole stream", got, all)
	for id, first := range map[string]uint64{"a": 1, "c": 2, "k": 4, "t": 8} {
		for _, ev := range got {
			if ev.Id == id {
				if ev.Seq != first {
					t.Errorf("item %s first appears at seq %d, want its place %d", id, ev.Seq, first)
				}
				break
			}
		}
	}
}

func TestReplayOfAnyWindowOnTopOfWhatAReaderHoldsEqualsTheStream(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	keep(t, l, "s", history(), 1000)
	all, err := l.Since(bg, "s", 0, 1000)
	if err != nil {
		t.Fatal(err)
	}
	head := uint64(len(all))
	for after := uint64(0); after <= head; after++ {
		for upto := after; upto <= head; upto++ {
			window, err := l.Replay(bg, "s", after, upto)
			if err != nil {
				t.Fatal(err)
			}
			for _, ev := range window {
				if ev.Seq <= after || ev.Seq > upto {
					t.Fatalf("window (%d, %d] holds seq %d", after, upto, ev.Seq)
				}
			}
			if upto > after && (len(window) == 0 || window[len(window)-1].Seq != upto) {
				t.Fatalf("window (%d, %d] does not end at %d", after, upto, upto)
			}
			held := append(clones(all[:after]), window...)
			sameItems(t, "window", held, all[:upto])
		}
	}
}

func TestReplayReadsOnlyItsStream(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	keep(t, l, "s", []*pb.StreamEvent{chat("a", "mine", false)}, 1000)
	keep(t, l, "other", []*pb.StreamEvent{chat("a", "theirs", false), chat("b", "theirs", false)}, 1000)
	got, err := l.Replay(bg, "s", 0, 100)
	if err != nil || len(got) != 1 || got[0].GetChatMessage().GetText() != "mine" {
		t.Fatalf("Replay = %v, %v", got, err)
	}
	if none, err := l.Replay(bg, "nothing", 0, 100); err != nil || len(none) != 0 {
		t.Fatalf("Replay of a stream with nothing = %v, %v", none, err)
	}
}

func TestCompactShrinksOldItemsWithoutChangingWhatAnyReaderEndsWith(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	old := time.Now().Add(-48 * time.Hour).UnixMilli()
	keep(t, l, "s", history(), old)
	before, err := l.Since(bg, "s", 0, 1000)
	if err != nil {
		t.Fatal(err)
	}
	removed, err := l.Compact(bg, time.Now().Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	after, err := l.Since(bg, "s", 0, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if removed == 0 || int64(len(before)-len(after)) != removed {
		t.Fatalf("Compact said %d removed; rows went from %d to %d", removed, len(before), len(after))
	}
	sameItems(t, "a reader from the start", after, before)
	kept := map[uint64]bool{}
	for _, ev := range after {
		kept[ev.Seq] = true
	}
	for id, first := range map[string]uint64{"a": 1, "c": 2, "k": 4, "t": 8, "single": 13, "x": 15} {
		if !kept[first] {
			t.Errorf("the first event of %s (seq %d) was removed", id, first)
		}
	}
	// A reader that already holds the stream up to any seq reads the rest and ends with the same state.
	for held := range len(before) + 1 {
		var rest []*pb.StreamEvent
		for _, ev := range after {
			if ev.Seq > uint64(held) {
				rest = append(rest, ev)
			}
		}
		sameItems(t, "a reader that held some", append(clones(before[:held]), clones(rest)...), before)
	}
	if head, _ := l.Head(bg, "s"); head != uint64(len(before)) {
		t.Fatalf("the head moved to %d", head)
	}
	again, err := l.Compact(bg, time.Now().Add(-24*time.Hour))
	if err != nil || again != 0 {
		t.Fatalf("a second pass removed %d (%v)", again, err)
	}
}

func TestCompactLeavesWhatIsNewerThanTheCutoff(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	keep(t, l, "s", history(), time.Now().UnixMilli())
	removed, err := l.Compact(bg, time.Now().Add(-24*time.Hour))
	if err != nil || removed != 0 {
		t.Fatalf("Compact removed %d new rows (%v)", removed, err)
	}
	if rowCount(t, l, "s") != len(history()) {
		t.Fatal("rows changed")
	}
}

func TestCompactFoldsOnlyTheOldPartOfAnItemThatIsStillGrowing(t *testing.T) {
	t.Parallel()
	l := New(dbtest.Pool(t))
	old := time.Now().Add(-48 * time.Hour).UnixMilli()
	keep(t, l, "s", []*pb.StreamEvent{agent("a", "1", false), agent("a", "2", true), agent("a", "3", true), agent("a", "4", true)}, old)
	keep(t, l, "s", []*pb.StreamEvent{agent("a", "5", true), agent("a", "6", true)}, time.Now().UnixMilli())
	before, _ := l.Since(bg, "s", 0, 100)
	removed, err := l.Compact(bg, time.Now().Add(-24*time.Hour))
	if err != nil || removed != 2 {
		t.Fatalf("Compact removed %d (%v), want the two old events in the middle", removed, err)
	}
	after, _ := l.Since(bg, "s", 0, 100)
	if len(after) != 4 || after[0].Seq != 1 || after[1].Seq != 4 || after[2].Seq != 5 || after[3].Seq != 6 {
		t.Fatalf("rows left: %v", after)
	}
	if m := after[1].GetAgentMessage(); m.Text != "1234" || m.Append {
		t.Fatalf("the last old event is %v, want the whole old text and no append", m)
	}
	sameItems(t, "a reader from the start", after, before)
	if got := applyAll(after)["a"].GetAgentMessage().GetText(); got != "123456" {
		t.Fatalf("the message folds to %q", got)
	}
}
