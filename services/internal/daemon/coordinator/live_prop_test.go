package coordinator

import (
	"context"
	"sync"
	"testing"
	"time"

	"pgregory.net/rapid"

	pb "example.com/app/services/gen/protocolv1"
)

func liveEvent(kind int, id string) *pb.StreamEvent {
	ev := &pb.StreamEvent{Id: id}
	switch kind {
	case 0:
		ev.Body = &pb.StreamEvent_Thought{Thought: &pb.Thought{Text: "t"}}
	case 1:
		ev.Body = &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "m"}}
	case 2:
		ev.Body = &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{}}
	default:
		ev.Body = &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{State: "running"}} // not live output
	}
	return ev
}

// Bug: the coordinator service sends the host's text in batches while a tool call is its own request, so a message
// posted with post_message could land in the chat ahead of the text written before it (PR 101, 8e7e701).
// Property: for any run of host output and tool calls, with a sender that takes any number of events at a time,
// every live event written before a tool call has been sent by the time settle returns, in the order written.
func TestSettleSendsTextBeforeTheToolCall(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		l := &liveOut{ch: make(chan *pb.StreamEvent, 1024), done: make(chan struct{})}
		batch := rapid.IntRange(1, 7).Draw(t, "batch")
		var mu sync.Mutex
		var sent []string // what the broker received, tool calls included
		go func() {
			defer close(l.done)
			for ev := range l.ch {
				evs := []*pb.StreamEvent{ev}
			more:
				for len(evs) < batch {
					select {
					case ev, ok := <-l.ch:
						if !ok {
							break more
						}
						evs = append(evs, ev)
					default:
						break more
					}
				}
				mu.Lock()
				for _, ev := range evs {
					sent = append(sent, ev.Id)
				}
				mu.Unlock()
				l.sent(len(evs))
			}
		}()
		var want []string
		steps := rapid.IntRange(0, 40).Draw(t, "steps")
		for i := range steps {
			id := string(rune('a'+i%26)) + string(rune('a'+i/26))
			if rapid.IntRange(0, 4).Draw(t, "tool call") == 0 {
				l.settle(context.Background())
				mu.Lock()
				sent = append(sent, "call:"+id)
				mu.Unlock()
				want = append(want, "call:"+id)
				continue
			}
			kind := rapid.IntRange(0, 3).Draw(t, "kind")
			l.add(liveEvent(kind, id))
			if kind < 3 {
				want = append(want, id)
			}
		}
		l.add(nil)
		l.close()
		mu.Lock()
		defer mu.Unlock()
		if len(sent) != len(want) {
			t.Fatalf("sent %v\nwant %v", sent, want)
		}
		for i := range want {
			if sent[i] != want[i] {
				t.Fatalf("out of order at %d: sent %v\nwant %v", i, sent, want)
			}
		}
		if l.queued != 0 {
			t.Fatalf("%d events still counted as queued", l.queued)
		}
	})
}

// Bug: the same one (PR 101). settle must never hold a tool call for long, and must not hang when nothing is queued.
// Property: with nothing queued, settle returns at once however many times it is called.
func TestSettleReturnsAtOnceWhenIdle(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		l := &liveOut{ch: make(chan *pb.StreamEvent, 8), done: make(chan struct{})}
		for range rapid.IntRange(1, 5).Draw(t, "calls") {
			start := time.Now()
			l.settle(context.Background())
			if d := time.Since(start); d > 500*time.Millisecond {
				t.Fatalf("settle took %s with nothing queued", d)
			}
		}
	})
}
