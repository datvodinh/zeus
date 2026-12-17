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
