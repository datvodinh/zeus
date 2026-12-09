package spool

import (
	"strings"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func ids(evs []*pb.StreamEvent) string {
	var out strings.Builder
	for _, e := range evs {
		out.WriteString(e.GetId())
	}
	return out.String()
}

func filled(names ...string) *Spool {
	s := New()
	for _, n := range names {
		s.Add(&pb.StreamEvent{Id: n})
	}
	return s
}

func TestANewSpoolIsEmptyAndNumbersFromOne(t *testing.T) {
	t.Parallel()
	s := New()
	first, evs := s.Pending(10)
	if !s.Empty() || first != 1 || len(evs) != 0 {
		t.Fatalf("a new spool: empty %v, first %d, %d events", s.Empty(), first, len(evs))
	}
}

func TestPendingReturnsTheOldestEventsUpToTheLimit(t *testing.T) {
	t.Parallel()
	s := filled("a", "b", "c")
	for _, c := range []struct {
		limit int
		want  string
	}{{0, ""}, {1, "a"}, {2, "ab"}, {3, "abc"}, {100, "abc"}} {
		first, evs := s.Pending(c.limit)
		if first != 1 || ids(evs) != c.want {
			t.Errorf("Pending(%d) = %d, %q, want 1, %q", c.limit, first, ids(evs), c.want)
		}
	}
}

func TestPendingReturnsACopyTheCallerMayChange(t *testing.T) {
	t.Parallel()
	s := filled("a", "b")
	_, evs := s.Pending(2)
	evs[0] = &pb.StreamEvent{Id: "x"}
	if _, again := s.Pending(2); ids(again) != "ab" {
		t.Fatalf("changing the returned slice changed the spool: %q", ids(again))
	}
}

func TestAckDropsEventsUpToAndIncludingTheNumber(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		acks      []uint64
		wantFirst uint64
		want      string
	}{
		{"nothing acknowledged", nil, 1, "abcd"},
		{"zero acknowledges nothing", []uint64{0}, 1, "abcd"},
		{"the first", []uint64{1}, 2, "bcd"},
		{"up to the third", []uint64{3}, 4, "d"},
		{"all of them", []uint64{4}, 5, ""},
		{"past the last one drops only what is there", []uint64{99}, 5, ""},
		{"an older acknowledgement after a newer one changes nothing", []uint64{3, 1, 2}, 4, "d"},
		{"the same one twice", []uint64{2, 2}, 3, "cd"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := filled("a", "b", "c", "d")
			for _, a := range c.acks {
				s.Ack(a)
			}
			first, evs := s.Pending(10)
			if first != c.wantFirst || ids(evs) != c.want {
				t.Fatalf("after %v: first %d, %q, want %d, %q", c.acks, first, ids(evs), c.wantFirst, c.want)
			}
			if s.Empty() != (c.want == "") {
				t.Fatalf("Empty = %v with %q pending", s.Empty(), ids(evs))
			}
		})
	}
}

func TestEventsAddedAfterAnAckKeepTheirNumbers(t *testing.T) {
	t.Parallel()
	s := filled("a", "b")
	s.Ack(99)
	s.Add(&pb.StreamEvent{Id: "c"})
	first, evs := s.Pending(10)
	if first != 3 || ids(evs) != "c" {
		t.Fatalf("the third event is numbered %d (%q), want 3", first, ids(evs))
	}
}

func TestAddKicksOnceHoweverManyEventsWait(t *testing.T) {
	t.Parallel()
	s := New()
	select {
	case <-s.Kick():
		t.Fatal("a new spool kicked")
	default:
	}
	s.Add(&pb.StreamEvent{Id: "a"})
	s.Add(&pb.StreamEvent{Id: "b"})
	select {
	case <-s.Kick():
	default:
		t.Fatal("adding an event did not kick")
	}
	select {
	case <-s.Kick():
		t.Fatal("two adds left two kicks: a sender would wake for nothing")
	default:
	}
}

func TestDrainReturnsAtOnceWhenEmptyAndAfterTheWaitWhenNot(t *testing.T) {
	t.Parallel()
	start := time.Now()
	New().Drain(time.Minute)
	if time.Since(start) > 10*time.Second {
		t.Fatal("draining an empty spool waited")
	}
	s := filled("a")
	<-s.Kick()
	start = time.Now()
	s.Drain(50 * time.Millisecond)
	if time.Since(start) < 50*time.Millisecond {
		t.Fatal("Drain returned before its wait with an event unacknowledged")
	}
	select {
	case <-s.Kick():
	default:
		t.Fatal("Drain did not kick the sender")
	}
}

func TestDrainReturnsOnceTheSenderHasAcknowledgedEverything(t *testing.T) {
	t.Parallel()
	s := filled("a", "b")
	go func() {
		<-s.Kick()
		first, evs := s.Pending(10)
		s.Ack(first + uint64(len(evs)) - 1)
	}()
	done := make(chan struct{})
	go func() {
		s.Drain(time.Minute)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("Drain did not return after everything was acknowledged")
	}
	if !s.Empty() {
		t.Fatal("Drain returned with events pending")
	}
}
