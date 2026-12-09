package coordinator

import (
	"context"
	"fmt"
	"slices"
	"testing"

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
	// Nothing is queued, so settle has nothing to wait for and returns at once.
	l.settle(context.Background())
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

func TestSettleReturnsWhenItsContextEndsThoughTheBrokerIsBehind(t *testing.T) {
	t.Parallel()
	// No sender drains this one: the broker never catches up.
	l := &liveOut{ch: make(chan *pb.StreamEvent, 4), done: make(chan struct{})}
	l.add(liveEvent(1, "a"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	l.settle(ctx)
}

func TestOutputPastTheQueueIsDroppedWithoutHoldingSettle(t *testing.T) {
	t.Parallel()
	l := &liveOut{ch: make(chan *pb.StreamEvent, 2), done: make(chan struct{})}
	for i := range 5 {
		l.add(liveEvent(1, fmt.Sprintf("e%d", i)))
	}
	// A sender that takes the two that fit: the three dropped ones must not be waited for.
	l.sent(len(l.ch))
	l.settle(context.Background())
	l.mu.Lock()
	queued := l.queued
	l.mu.Unlock()
	if queued != 0 {
		t.Fatalf("%d events still counted as queued", queued)
	}
}
