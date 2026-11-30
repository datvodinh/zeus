package spool

import (
	"sync"
	"testing"
	"time"

	"pgregory.net/rapid"

	pb "example.com/app/services/gen/protocolv1"
)

// Bug: an agent's own tool call (report_output, post_progress) goes to the broker as a direct request while the
// run's events ship in batches, so when a batch was slow the output landed before the tool calls that came before
// it (PR 86, 1422281). The fix leans on the spool: every event keeps its number until the broker has it.
// Property: for any mix of adds, sends and acknowledgements (late, repeated or ahead of what exists), the spool
// hands out exactly the events not yet acknowledged, in the order they were added, numbered from 1 with no gap.
func TestSpoolKeepsOrderUntilAcknowledged(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := New()
		var all []*pb.StreamEvent // every event added; all[i] has dseq i+1
		acked := 0                // events the broker has, as a count
		t.Repeat(map[string]func(*rapid.T){
			"add": func(t *rapid.T) {
				ev := &pb.StreamEvent{Id: rapid.String().Draw(t, "id")}
				s.Add(ev)
				all = append(all, ev)
			},
			"ack": func(t *rapid.T) {
				upto := rapid.IntRange(0, len(all)+3).Draw(t, "upto")
				s.Ack(uint64(upto))
				acked = max(acked, min(upto, len(all)))
			},
			"": func(t *rapid.T) {
				limit := rapid.IntRange(0, 8).Draw(t, "max")
				first, evs := s.Pending(limit)
				if first != uint64(acked)+1 {
					t.Fatalf("first pending is %d, want %d", first, acked+1)
				}
				if want := min(limit, len(all)-acked); len(evs) != want {
					t.Fatalf("%d pending, want %d", len(evs), want)
				}
				for i, ev := range evs {
					if ev != all[acked+i] {
						t.Fatalf("pending %d is not event %d", i, acked+i+1)
					}
				}
				if s.Empty() != (acked == len(all)) {
					t.Fatalf("Empty is %v with %d of %d acknowledged", s.Empty(), acked, len(all))
				}
			},
		})
	})
}

// Bug: the same one (PR 86). The direct call now waits in Drain first.
// Property: with a sender that takes any number of events at a time, the broker has every event added before
// Drain by the time Drain returns, so a call sent after it can't overtake them.
func TestDrainLeavesNothingBehind(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := New()
		batch := rapid.IntRange(1, 5).Draw(t, "batch")
		n := rapid.IntRange(0, 40).Draw(t, "events")
		var mu sync.Mutex
		var got []string // what the broker received, in order
		stop := make(chan struct{})
		var wg sync.WaitGroup
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				case <-s.Kick():
				}
				for {
					first, evs := s.Pending(batch)
					if len(evs) == 0 {
						break
					}
					mu.Lock()
					for _, ev := range evs {
						got = append(got, ev.Id)
					}
					mu.Unlock()
					s.Ack(first + uint64(len(evs)) - 1)
				}
			}
		})
		for i := range n {
			s.Add(&pb.StreamEvent{Id: string(rune('a' + i))})
		}
		s.Drain(5 * time.Second)
		mu.Lock()
		got = append(got, "call")
		mu.Unlock()
		close(stop)
		wg.Wait()
		if len(got) != n+1 || got[n] != "call" {
			t.Fatalf("the call overtook events: %v", got)
		}
		for i := range n {
			if got[i] != string(rune('a'+i)) {
				t.Fatalf("events out of order: %v", got)
			}
		}
	})
}
