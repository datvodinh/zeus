package threads

import (
	"flag"
	"fmt"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: retention kept only the last event of each item, so a message streamed in appends came back after a month
// as its last few characters, and an app holding a cursor inside the compacted part saw something else than a
// fresh one (fixed by eventlog.Compact, 25b73a2 and 5790b91).
// Property: for any stored streams, any part of each that is old enough for retention, and any place a returning
// app holds a stream up to, compaction changes nothing a screen shows: the stored log folds to what it folded to
// before, what the app held plus the replay folds to the same, and the cursor still ends at the head. (An item's
// append flag is not something a screen shows: compaction stores a streamed text whole.)
func TestRetentionFoldsLikeBefore(t *testing.T) {
	// Retention runs when the computer's project side starts, so each case restarts it: 20 cases, not rapid's 100.
	if f := flag.Lookup("rapid.checks"); f != nil && f.Value.String() == f.DefValue {
		_ = f.Value.Set("20")
		defer func() { _ = f.Value.Set(f.DefValue) }()
	}
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	coord := b.StartCoordinator("")
	sc := coord.RecordsSchema()
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		type stream struct {
			name string
			all  []*pb.StreamEvent
		}
		var streams []stream
		for range rapid.IntRange(4, 12).Draw(rt, "streams") {
			n++
			pr := kit.NewProject(t, app, fmt.Sprintf("Retention %d", n))
			name := "chat:" + pr.Id
			kinds := map[string]int{}
			count := rapid.IntRange(1, 24).Draw(rt, "events")
			// Everything before here is a month old; the rest is from the last minute and must be left alone.
			oldUpTo := rapid.IntRange(0, count).Draw(rt, "old up to")
			for i := range count {
				ev := storedEvent(rt, kinds)
				ev.Stream = name
				if i < oldUpTo {
					ev.TsMs -= (31 * 24 * time.Hour).Milliseconds()
				}
				body, err := protojson.Marshal(ev)
				if err != nil {
					rt.Fatal(err)
				}
				b.SQL(`WITH head AS (
					  INSERT INTO `+sc+`.stream_heads (stream, seq) VALUES ($1, 1)
					  ON CONFLICT (stream) DO UPDATE SET seq = `+sc+`.stream_heads.seq + 1 RETURNING seq)
					INSERT INTO `+sc+`.events (stream, seq, id, kind, ts, body)
					SELECT $1, head.seq, $2, $3, $4, jsonb_set($5::jsonb, '{seq}', to_jsonb(head.seq::text)) FROM head`,
					name, ev.Id, ev.Kind, time.UnixMilli(ev.TsMs), string(body))
			}
			streams = append(streams, stream{name, storedEvents(t, b, name)})
		}

		// Retention runs when the project side starts, and says so only when it removed something: three old states
		// of one item in a stream of their own make sure it does (the middle one goes).
		month := time.Now().Add(-31 * 24 * time.Hour)
		for seq, state := range []string{"starting", "running", "idle"} {
			b.SQL(`INSERT INTO `+sc+`.events (stream, seq, id, kind, ts, body) VALUES ($1, $2::bigint, 'z', 'session_state', $3,
				jsonb_build_object('id', 'z', 'seq', ($2::bigint)::text, 'stream', $1::text, 'kind', 'session_state', 'sessionState', jsonb_build_object('state', $4::text)))`,
				fmt.Sprintf("marker:%d", n), seq+1, month, state)
		}
		coord.Proc.Stop()
		coord.Run()
		stack.Eventually(t, 20*time.Second, "compaction ran", func() bool { return strings.Contains(coord.Proc.Output(), "compacted events") })
		stack.Eventually(t, 20*time.Second, "the computer serves its projects again", func() bool {
			fresh := br.Open()
			defer fresh.Close()
			if _, err := fresh.Try(&pb.Request_Subscribe{Subscribe: &pb.Subscribe{Streams: []*pb.StreamCursor{{Stream: streams[0].name}}}}); err != nil {
				return false
			}
			got := fresh.Events(streams[0].name)
			return len(got) > 0 && got[len(got)-1].Seq == kit.Fold(streams[0].all).Seq && canHost(app)
		})

		for _, s := range streams {
			want := kit.Fold(s.all)
			kept := storedEvents(t, b, s.name)
			if len(kept) > len(s.all) {
				rt.Fatalf("%d events stored after compaction, %d before", len(kept), len(s.all))
			}
			if got := kit.Fold(kept); screen(got) != screen(want) {
				rt.Fatalf("the compacted log folds to something else%s\nbefore: %v\nafter: %v", differs(want, got), s.all, kept)
			}
			for since := 0; since <= len(s.all); since++ {
				held := kit.Fold(s.all[:since])
				fresh := br.Open()
				fresh.SubscribeFrom(s.name, uint64(since))
				got := fresh.Events(s.name)
				fresh.Close()
				last := uint64(since)
				for _, ev := range got {
					if ev.Seq <= last {
						rt.Fatalf("from %d: seq %d after %d\nbefore: %v\nafter: %v\nreplay: %v", since, ev.Seq, last, s.all, kept, got)
					}
					last = ev.Seq
				}
				held.Apply(got...)
				if held.Seq != want.Seq {
					rt.Fatalf("from %d: the cursor ends at %d, the head is %d\nbefore: %v\nafter: %v\nreplay: %v", since, held.Seq, want.Seq, s.all, kept, got)
				}
				if screen(held) != screen(want) {
					rt.Fatalf("from %d: after compaction the replay folds to something else%s\nbefore: %v\nafter: %v\nreplay: %v", since, differs(want, held), s.all, kept, got)
				}
			}
		}
	})
}

// canHost says a connected computer can take a new project.
func canHost(app *stack.App) bool {
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.CanHost && m.Online {
			return true
		}
	}
	return false
}

// screen is a folded stream's fingerprint without the append flags of its text items.
func screen(f *kit.Folded) string {
	c := &kit.Folded{Seq: f.Seq, Order: f.Order, Items: map[string]*pb.StreamEvent{}}
	for k, ev := range f.Items {
		ev = proto.Clone(ev).(*pb.StreamEvent)
		switch b := ev.Body.(type) {
		case *pb.StreamEvent_AgentMessage:
			b.AgentMessage.Append = false
		case *pb.StreamEvent_ChatMessage:
			b.ChatMessage.Append = false
		case *pb.StreamEvent_Thought:
			b.Thought.Append = false
		}
		c.Items[k] = ev
	}
	return c.Print()
}

// differs names the items two folded streams disagree on.
func differs(want, got *kit.Folded) string {
	var out strings.Builder
	if fmt.Sprint(want.Order) != fmt.Sprint(got.Order) {
		fmt.Fprintf(&out, "\norder %v, want %v", got.Order, want.Order)
	}
	for _, k := range want.Order {
		if a, b := want.Items[k], got.Items[k]; b == nil || !proto.Equal(a, b) {
			fmt.Fprintf(&out, "\nitem %s: %v\n   want: %v", k, b, a)
		}
	}
	return out.String()
}
