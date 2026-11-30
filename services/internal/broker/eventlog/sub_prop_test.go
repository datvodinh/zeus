package eventlog

import (
	"testing"

	"pgregory.net/rapid"

	pb "example.com/app/services/gen/protocolv1"
)

// Bug: a live event dropped from a full subscriber buffer was only noticed when a later event arrived, so the end
// of a burst never reached the app until something else happened (PR 128). The fix tells the subscriber it is
// behind.
// Property: for any buffer size and any mix of events published and read, the subscriber gets events in order,
// and whenever it has not been handed everything published so far, it has been told it is behind.
func TestSubscriberIsToldWhenItMissedAnEvent(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		l := &Log{subs: map[string]map[*Sub]struct{}{}}
		sub := NewSub(rapid.IntRange(1, 8).Draw(t, "buffer"))
		l.Subscribe("s", sub)
		var published, last uint64
		dropped, told := false, false
		read := func() bool {
			select {
			case ev := <-sub.C:
				if ev.Seq <= last {
					t.Fatalf("event %d came after %d", ev.Seq, last)
				}
				if ev.Seq != last+1 {
					dropped = true
				}
				last = ev.Seq
				return true
			default:
				return false
			}
		}
		for range rapid.IntRange(0, 80).Draw(t, "steps") {
			if rapid.IntRange(0, 2).Draw(t, "publish two in three") > 0 {
				published++
				l.publish(&pb.StreamEvent{Stream: "s", Seq: published})
			} else {
				read()
			}
		}
		for read() {
		}
		select {
		case <-sub.Behind:
			told = true
		default:
		}
		if (dropped || last != published) && !told {
			t.Fatalf("read up to %d of %d and was never told it is behind", last, published)
		}
		if told && !dropped && last == published {
			t.Fatal("told it is behind with nothing missed")
		}
	})
}
