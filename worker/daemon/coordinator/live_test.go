package coordinator

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/utils/toolname"
)

func TestForwardSendsLiveOutputToTheBrokerInOrderUnderItsWake(t *testing.T) {
	t.Parallel()
	ln, b := connect(t, nil)
	s := New(Config{Home: t.TempDir()}, quiet(), ln)
	l := s.forward(context.Background(), &turn{}, &pb.Wake{Id: "wake-7", Attempt: 3})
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
		if ce.Wake != "wake-7" || ce.Attempt != 3 {
			t.Fatalf("events under hand-out %d of wake %q", ce.Attempt, ce.Wake)
		}
		if ce.First != int64(len(got)+1) {
			t.Fatalf("a batch after %d events begins at %d", len(got), ce.First)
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

func TestAClaimReturnsWhenItsContextEndsThoughTheBrokerIsBehind(t *testing.T) {
	t.Parallel()
	// No sender drains this one: the broker never catches up.
	l := newLiveOut(quiet())
	l.add(toolEvent("t:1", "usage", "in_progress", 0))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if l.claim(ctx, "usage") {
		t.Fatal("the claim went on as if the broker had the event")
	}
}

func TestAToolCallWaitsForTheTextBeforeItHoweverLongThatTakes(t *testing.T) {
	t.Parallel()
	l := newLiveOut(quiet())
	fire := make(chan time.Time, 1)
	l.after = func(time.Duration) <-chan time.Time { return fire }
	there := make(chan struct{})
	go l.run(func(int64, []*pb.StreamEvent) error { <-there; return nil })
	l.add(liveEvent(1, "x"))
	l.add(toolEvent("t:1", "fleet", "in_progress", 0))
	went := make(chan bool)
	go func() { went <- l.claim(context.Background(), "fleet") }()
	eventually(t, "the call to find its ToolCall", func() bool {
		l.mu.Lock()
		defer l.mu.Unlock()
		return l.calls[0].claimed
	})
	fire <- time.Time{}
	select {
	case <-went:
		t.Fatal("the call went on before the text ahead of it was there")
	case <-time.After(100 * time.Millisecond):
	}
	close(there)
	if !<-went {
		t.Fatal("the call went on as if its ToolCall never came")
	}
	l.close()
}

func TestOutputTheProjectRefusesStopsTheTurn(t *testing.T) {
	t.Parallel()
	ln, b := connect(t, func(*pb.Request) (*pb.Response, error) {
		return nil, wire.Errf("forbidden", "this computer does not run that wake")
	})
	s := New(Config{Home: t.TempDir()}, quiet(), ln)
	ctx, stop := context.WithCancel(context.Background())
	l := s.forward(ctx, &turn{stop: stop}, &pb.Wake{Id: "w", Attempt: 1})
	l.add(liveEvent(1, "x"))
	select {
	case <-ctx.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the turn goes on for nobody")
	}
	eventually(t, "the output to be given up", func() bool {
		l.mu.Lock()
		defer l.mu.Unlock()
		return l.refused
	})
	l.add(liveEvent(1, "y"))
	if l.claim(context.Background(), "fleet") {
		t.Fatal("a call of a turn that was given up said its text is there")
	}
	l.close()
	if n := len(b.all()); n != 1 {
		t.Fatalf("%d batches were sent to a project that takes none, want 1", n)
	}
}

func TestAToolCallWithNoEventInTheStreamGoesOnAfterTheBound(t *testing.T) {
	t.Parallel()
	log, book := recording()
	l := newLiveOut(log)
	fire := make(chan time.Time)
	var asked time.Duration
	l.after = func(d time.Duration) <-chan time.Time {
		asked = d
		return fire
	}
	go l.run(func(int64, []*pb.StreamEvent) error { return nil })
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

func TestEveryHostsNameForACoordinatorToolIsThatTool(t *testing.T) {
	t.Parallel()
	for _, tool := range Tools() {
		for _, name := range []string{tool.Name, "mcp__coordinator__" + tool.Name, "coordinator_" + tool.Name, "coordinator." + tool.Name, tool.Name + " (coordinator MCP Server)"} {
			if got := toolname.In(name, toolList()); got != tool.Name {
				t.Errorf("%q stands for %q, want %q", name, got, tool.Name)
			}
		}
	}
	for _, name := range []string{"", "other", "Look at the threads", "list_threadsx", "xlist_threads", "list_threads_now", "mcp__github__create_issue"} {
		if got := toolname.In(name, toolList()); got != "" {
			t.Errorf("%q stands for %q", name, got)
		}
	}
}
