package coordinator

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestForwardSendsLiveOutputToTheBrokerInOrderUnderItsWake(t *testing.T) {
	t.Parallel()
	conn, b := connect(t, nil)
	l := forward(context.Background(), conn, "wake-7", quiet())
	var want []string
	for i := range 450 {
		id := fmt.Sprintf("e%d", i)
		l.add(liveEvent(i%3, id))
		want = append(want, id)
	}
	l.close()
	var got []string
	for _, r := range b.all() {
		ce := r.GetCoordEvents()
		if ce == nil {
			t.Fatalf("an unexpected call: %v", r)
		}
		if ce.Wake != "wake-7" {
			t.Fatalf("events under wake %q", ce.Wake)
		}
		if len(ce.Events) == 0 || len(ce.Events) > 200 {
			t.Fatalf("a batch of %d events", len(ce.Events))
		}
		for _, ev := range ce.Events {
			got = append(got, ev.Id)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the broker received %d events out of order or incomplete, want %d", len(got), len(want))
	}
}

func TestOnlyThoughtsTextAndToolCallsAreLiveOutput(t *testing.T) {
	t.Parallel()
	conn, b := connect(t, nil)
	l := forward(context.Background(), conn, "wake-8", quiet())
	l.add(nil)
	l.add(liveEvent(3, "state"))
	l.add(&pb.StreamEvent{Id: "end", Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{}}})
	l.add(&pb.StreamEvent{Id: "other", Body: &pb.StreamEvent_Other{Other: &pb.Other{}}})
	l.add(liveEvent(1, "text"))
	l.close()
	var ids []string
	for _, r := range b.all() {
		for _, ev := range r.GetCoordEvents().GetEvents() {
			ids = append(ids, ev.Id)
		}
	}
	if !slices.Equal(ids, []string{"text"}) {
		t.Fatalf("the broker received %v, want only the text", ids)
	}
}

func TestAClaimReturnsWhenItsContextEndsThoughTheBrokerIsBehind(t *testing.T) {
	t.Parallel()
	// No sender drains this one: the broker never catches up.
	l := newLiveOut(4, quiet())
	l.add(toolEvent("t:1", "usage", "in_progress", 0))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if l.claim(ctx, "usage") {
		t.Fatal("the claim went on as if the broker had the event")
	}
}

func TestAToolCallPastTheQueueWaitsOnlyForWhatWasQueued(t *testing.T) {
	t.Parallel()
	l := newLiveOut(2, quiet())
	for i := range 4 {
		l.add(liveEvent(1, fmt.Sprintf("e%d", i)))
	}
	l.add(toolEvent("t:1", "fleet", "in_progress", 0))
	var got []string
	go l.run(func(batch []*pb.StreamEvent) {
		for _, ev := range batch {
			got = append(got, ev.Id)
		}
	})
	if !l.claim(context.Background(), "fleet") {
		t.Fatal("the claim waited out the bound")
	}
	l.close()
	if !slices.Equal(got, []string{"e0", "e1"}) {
		t.Fatalf("the broker received %v", got)
	}
}

func TestAToolCallWithNoEventInTheStreamGoesOnAfterTheBound(t *testing.T) {
	t.Parallel()
	log, book := recording()
	l := newLiveOut(8, log)
	fire := make(chan time.Time)
	var asked time.Duration
	l.after = func(d time.Duration) <-chan time.Time {
		asked = d
		return fire
	}
	go l.run(func([]*pb.StreamEvent) {})
	// A ToolCall for another tool, and one already taken, do not let it go on.
	l.add(toolEvent("t:1", "usage", "in_progress", 0))
	l.add(toolEvent("t:2", "list_threads", "completed", 0))
	went := make(chan bool)
	go func() { went <- l.claim(context.Background(), "list_threads") }()
	select {
	case <-went:
		t.Fatal("the call went on with no ToolCall of its own in the stream")
	case <-time.After(100 * time.Millisecond):
	}
	fire <- time.Time{}
	if <-went {
		t.Fatal("a call past the bound said it had its event")
	}
	if asked != 10*time.Second {
		t.Fatalf("the bound is %s", asked)
	}
	if out := book.String(); !strings.Contains(out, "level=WARN") || !strings.Contains(out, "tool=list_threads") {
		t.Fatalf("the log has %q", out)
	}
	l.close()
}

func TestAClaimTakesTheOldestToolCallOfItsToolOnce(t *testing.T) {
	t.Parallel()
	l := newLiveOut(8, quiet())
	l.add(toolEvent("t:1", "list_threads", "in_progress", 0))
	l.add(toolEvent("t:1", "list_threads", "in_progress", 0))
	l.add(liveEvent(1, "between"))
	l.add(toolEvent("t:2", "list_threads", "in_progress", 2))
	l.add(toolEvent("t:3", "usage", "in_progress", 1))
	go l.run(func([]*pb.StreamEvent) {})
	for range 2 {
		if !l.claim(context.Background(), "list_threads") {
			t.Fatal("a claim waited out the bound")
		}
	}
	l.close()
	want := []toolMark{{seq: 1, tool: "list_threads", claimed: true}, {seq: 4, tool: "list_threads", claimed: true}, {seq: 5, tool: "usage"}}
	if !slices.Equal(l.calls, want) {
		t.Fatalf("the calls are %+v, want %+v", l.calls, want)
	}
}

func TestEveryHostsNameForACoordinatorToolIsThatTool(t *testing.T) {
	t.Parallel()
	for _, tool := range Tools() {
		for _, name := range []string{tool.Name, "mcp__coordinator__" + tool.Name, "coordinator_" + tool.Name, "coordinator." + tool.Name, tool.Name + " (coordinator MCP Server)"} {
			if got := coordTool(name); got != tool.Name {
				t.Errorf("%q stands for %q, want %q", name, got, tool.Name)
			}
		}
	}
	for _, name := range []string{"", "other", "Look at the threads", "list_threadsx", "xlist_threads", "list_threads_now", "mcp__github__create_issue"} {
		if got := coordTool(name); got != "" {
			t.Errorf("%q stands for %q", name, got)
		}
	}
}
