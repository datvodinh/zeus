package chat

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a coordinator's turn died with its computer's connection and its project waited for it forever. Property: however
// often a batch of live output or a call is sent again, also at once, and whatever writes fail, the chat gets every
// event once and in order, and a call is carried out once and always answers the same.
func TestWhatATurnSendsAgainCountsOnce(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		turn := &wakeTurn{}
		var kept []string
		next := int64(1)
		for range rapid.IntRange(1, 8).Draw(rt, "batches") {
			b := &pb.CoordEvents{First: next}
			for range rapid.IntRange(1, 4).Draw(rt, "events") {
				b.Events = append(b.Events, &pb.StreamEvent{Id: strconv.FormatInt(next, 10)})
				next++
			}
			// The computer sends the batch until one try is answered; the write of a try can fail, and the answer
			// of one that was written can be lost.
			for _, fate := range append(rapid.SliceOfN(rapid.SampledFrom([]string{"write fails", "answer lost"}), 0, 3).Draw(rt, "tries"), "answered") {
				err := turn.keep(b, func(evs []*pb.StreamEvent) error {
					if fate == "write fails" {
						return errStore
					}
					for _, ev := range evs {
						kept = append(kept, ev.Id)
					}
					return nil
				})
				if (err != nil) != (fate == "write fails") {
					rt.Fatalf("a batch whose %s: %v", fate, err)
				}
			}
		}
		var want []string
		for i := int64(1); i < next; i++ {
			want = append(want, strconv.FormatInt(i, 10))
		}
		if !slices.Equal(kept, want) {
			rt.Fatalf("the chat has %v, want %v", kept, want)
		}

		done := map[int64]int{}
		first := map[int64]string{}
		for _, call := range rapid.SliceOfN(rapid.Int64Range(1, 4), 1, 12).Draw(rt, "calls") {
			res, err := turn.once(context.Background(), call, func() (string, error) {
				done[call]++
				if call%2 == 0 {
					return "", errors.New("refused")
				}
				return fmt.Sprintf("answer %d", done[call]), nil
			})
			got := fmt.Sprint(res, err)
			if was, again := first[call]; again && was != got {
				rt.Fatalf("call %d answered %q, then %q", call, was, got)
			}
			first[call] = got
			if done[call] != 1 {
				rt.Fatalf("call %d was carried out %d times", call, done[call])
			}
		}
	})
}

// A call sent again while the first is still carried out waits for it.
func TestACallSentAgainWaitsForTheFirst(t *testing.T) {
	t.Parallel()
	turn := &wakeTurn{}
	started, release := make(chan struct{}), make(chan struct{})
	answers := make(chan string, 2)
	ask := func(do func() (string, error)) {
		res, _ := turn.once(context.Background(), 1, do)
		answers <- res
	}
	go ask(func() (string, error) { close(started); <-release; return "first", nil })
	<-started
	go ask(func() (string, error) { return "second", nil })
	close(release)
	if a, b := <-answers, <-answers; a != "first" || b != "first" {
		t.Fatalf("got %q and %q, want the first's answer twice", a, b)
	}
}

// Bug: a turn its computer no longer had (its daemon started again) kept its project busy forever. Property: whatever is
// handed out, ends, leaves and is heard, a computer speaks for a wake exactly while it runs the latest hand-out of it,
// and a turn is given back at the second heartbeat in a row that leaves it out and never while one names it.
func TestOnlyTheLatestHandOutCounts(t *testing.T) {
	type out struct {
		machine string
		attempt int32
		unheard int
		now     bool
	}
	rapid.Check(t, func(rt *rapid.T) {
		ctx := context.Background()
		s := unitCoordinator(&fakeHost{})
		wakes := []string{"wk_1", "wk_2", "wk_3"}
		machines := []string{"m1", "m2"}
		all := map[string][]*out{}
		drop := func(o *out) { o.now = false }
		each := func(do func(o *out, wake string)) {
			for _, wake := range wakes {
				for _, o := range all[wake] {
					if o.now {
						do(o, wake)
					}
				}
			}
		}
		for range rapid.IntRange(1, 40).Draw(rt, "steps") {
			wake, machine := rapid.SampledFrom(wakes).Draw(rt, "wake"), rapid.SampledFrom(machines).Draw(rt, "machine")
			switch rapid.SampledFrom([]string{"hand out", "hand out", "end", "heartbeat", "heartbeat", "older heartbeat", "leave"}).Draw(rt, "step") {
			case "hand out":
				if s.turn(wake) != nil {
					continue // one runs already
				}
				o := &out{machine: machine, attempt: int32(len(all[wake]) + 1), now: true}
				all[wake] = append(all[wake], o)
				s.handOut(store.Wake{ID: wake, Attempts: o.attempt}, machine)
			case "end":
				if turn := s.turn(wake); turn != nil {
					if !s.ended(wake, turn) || s.ended(wake, turn) {
						rt.Fatalf("a turn of %s did not end exactly once", wake)
					}
					drop(all[wake][len(all[wake])-1])
				}
			case "heartbeat":
				hb := &pb.MachineWakes{}
				each(func(o *out, wake string) {
					if o.machine != machine {
						return
					}
					if rapid.Bool().Draw(rt, "named") {
						hb.Wakes, o.unheard = append(hb.Wakes, &pb.RunningWake{Wake: wake, Attempt: o.attempt}), 0
						return
					}
					if o.attempt > 1 && rapid.Bool().Draw(rt, "names the one before") {
						hb.Wakes = append(hb.Wakes, &pb.RunningWake{Wake: wake, Attempt: o.attempt - 1})
					}
					if o.unheard++; o.unheard == 2 {
						drop(o)
					}
				})
				s.Reconcile(ctx, machine, hb)
			case "older heartbeat":
				s.Reconcile(ctx, machine, nil)
			case "leave":
				each(func(o *out, _ string) {
					if o.machine == machine {
						drop(o)
					}
				})
				s.MachineGone(ctx, machine)
			}
			for wake, outs := range all {
				for _, o := range outs {
					for _, m := range machines {
						if got, want := s.turnOf(m, wake, o.attempt) != nil, o.now && m == o.machine; got != want {
							rt.Fatalf("%s speaks for hand-out %d of %s: %v, want %v", m, o.attempt, wake, got, want)
						}
					}
				}
			}
		}
	})
}
