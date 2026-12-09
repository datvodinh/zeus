package eventlog

import (
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestOnlySubscribersOfAStreamGetItsEvents(t *testing.T) {
	t.Parallel()
	l := New(nil)
	a, b, other := NewSub(4), NewSub(4), NewSub(4)
	l.Subscribe("s", a)
	l.Subscribe("s", b)
	l.Subscribe("t", other)
	ev := &pb.StreamEvent{Stream: "s", Seq: 1}
	l.publish(ev)
	if got := <-a.C; got != ev {
		t.Fatalf("a got %v", got)
	}
	if got := <-b.C; got != ev {
		t.Fatalf("b got %v", got)
	}
	if len(other.C) != 0 {
		t.Fatal("a subscriber of another stream got the event")
	}
	l.Unsubscribe("s", a)
	l.Unsubscribe("s", a)
	l.Unsubscribe("never", a)
	l.publish(&pb.StreamEvent{Stream: "s", Seq: 2})
	if len(a.C) != 0 || len(b.C) != 1 {
		t.Fatalf("after unsubscribing: a has %d, b has %d", len(a.C), len(b.C))
	}
}

func TestAFullSubscriberIsToldOnceAndDoesNotHoldTheOthersBack(t *testing.T) {
	t.Parallel()
	l := New(nil)
	slow, fast := NewSub(1), NewSub(8)
	l.Subscribe("s", slow)
	l.Subscribe("s", fast)
	for i := range 5 {
		l.publish(&pb.StreamEvent{Stream: "s", Seq: uint64(i + 1)})
	}
	if len(fast.C) != 5 {
		t.Fatalf("the fast subscriber got %d of 5", len(fast.C))
	}
	if len(slow.C) != 1 || (<-slow.C).Seq != 1 {
		t.Fatal("the slow subscriber did not keep the first event")
	}
	if len(slow.Behind) != 1 {
		t.Fatalf("the slow subscriber was told %d times", len(slow.Behind))
	}
	if len(fast.Behind) != 0 {
		t.Fatal("the fast subscriber was told it is behind")
	}
}

func TestWatchedIsTrueForLocalSubscribersAndStreamsFollowedElsewhere(t *testing.T) {
	t.Parallel()
	l := New(nil)
	if l.Watched("s") {
		t.Fatal("a stream nobody follows is watched")
	}
	sub := NewSub(1)
	l.Subscribe("s", sub)
	if !l.Watched("s") || l.Watched("t") {
		t.Fatal("Watched does not follow the subscription")
	}
	l.Unsubscribe("s", sub)
	if l.Watched("s") {
		t.Fatal("a stream is still watched after its last subscriber left")
	}
	l.SetWatched([]string{"far1", "far2"})
	if !l.Watched("far1") || !l.Watched("far2") || l.Watched("s") {
		t.Fatal("SetWatched was not taken")
	}
	l.SetWatched([]string{"far2"})
	if l.Watched("far1") || !l.Watched("far2") {
		t.Fatal("SetWatched added to the list instead of replacing it")
	}
	l.SetWatched(nil)
	if l.Watched("far2") {
		t.Fatal("an empty list left a stream watched")
	}
}

func TestTapSeesEveryEventAlsoWithNoSubscriber(t *testing.T) {
	t.Parallel()
	l := New(nil)
	var seen []uint64
	l.Tap(func(ev *pb.StreamEvent) { seen = append(seen, ev.Seq) })
	l.publish(&pb.StreamEvent{Stream: "a", Seq: 1})
	l.publish(&pb.StreamEvent{Stream: "b", Seq: 7})
	if len(seen) != 2 || seen[0] != 1 || seen[1] != 7 {
		t.Fatalf("tap saw %v", seen)
	}
}

func TestAppendingNothingNeedsNoDatabase(t *testing.T) {
	t.Parallel()
	l := New(nil)
	evs, err := l.AppendMany(t.Context(), "s", nil)
	if err != nil || len(evs) != 0 {
		t.Fatalf("AppendMany(nil) = %v, %v", evs, err)
	}
}
