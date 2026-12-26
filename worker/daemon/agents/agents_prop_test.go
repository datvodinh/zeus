package agents

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness/harnesstest"
)

// Property: whatever ends at any moment, wherever a thread moves and whichever journals are lost or put back, every message
// is answered in order and each call carried out once. The project side has every word once and in order, and all of the
// work, with which the next computer goes on. Nothing is left on a computer but the same journal.
func TestAnAgentGoesOn(t *testing.T) {
	t.Parallel()
	v := newServer(t)
	rapid.Check(t, func(rt *rapid.T) {
		limits := quick
		limits.Idle = int64(rapid.SampledFrom([]int{10, 30, 90}).Draw(rt, "idle"))
		limits.Save = int64(rapid.SampledFrom([]int{2, 10, 100_000}).Draw(rt, "save"))
		y := newStory(rt, v, limits, 2)
		var want []string // the last word of every message that nothing stops
		// More than two programs in a row that come to nothing, and the agent gives up.
		stops, again, cut, ends := false, false, false, 2
		twice := false // a journal that was lost had programs that the next ones are named like
		fell := false  // the project side lost lines too, so nobody may know in which order some of it was said
		breaks := 2    // of a line to a keeper: after more in a row that one is ended
		ms := func(name string, some ...int) time.Duration {
			return time.Duration(rapid.SampledFrom(some).Draw(rt, name)) * time.Millisecond
		}
		for n := range rapid.IntRange(1, 12).Draw(rt, "things") {
			id, last, c := fmt.Sprintf("i%d", n), fmt.Sprintf("done %d", n), y.at
			var steps []step
			switch rapid.IntRange(0, 20).Draw(rt, "thing") {
			case 0, 1, 2, 3, 4, 5:
				for k := range rapid.IntRange(0, 4).Draw(rt, "steps") {
					mark := fmt.Sprintf("%d.%d", n, k)
					switch rapid.IntRange(0, 9).Draw(rt, "step") {
					case 0, 1:
						steps = append(steps, harnesstest.Say(mark))
					case 2, 3:
						steps = append(steps, step{Do: "sleep", Ms: rapid.IntRange(0, 8).Draw(rt, "ms")})
					case 4, 5:
						steps = append(steps, step{Do: "call", Text: "do", Args: json.RawMessage(fmt.Sprintf("%q", mark))})
					case 6:
						steps = append(steps, step{Do: "step", Text: rapid.SampledFrom([]string{"yes ", "no "}).Draw(rt, "asks") + mark})
					case 7:
						if ends > 0 {
							steps, again = append(steps, step{Do: "die", Text: "of " + mark, Once: y.thread.Id + mark}), true
							ends--
						}
					case 8, 9:
						steps = append(steps, step{Do: "write", Text: mark})
					}
				}
				steps = append(steps, harnesstest.Say(last))
			case 6:
				want, stops = nil, true
				y.say(&pb.AgentItem{Id: id, From: "human", Do: "stop"})
			case 7:
				want, stops = nil, true
				y.pause()
				time.Sleep(ms("paused", 0, 1, 5))
				y.resume(id)
			case 8, 9:
				c.kill()
				c.boot()
			case 10:
				c.now.s.Close()
				c.drop()
				c.boot()
			case 11:
				c.drop()
				time.Sleep(ms("offline", 0, 1, 5))
				c.connect()
			case 12:
				y.mu.Lock()
				y.away = rapid.IntRange(1, 4).Draw(rt, "away")
				y.mu.Unlock()
			case 13:
				y.mu.Lock()
				lasts := slices.Clone(c.lasts)
				y.mu.Unlock()
				if ends > 1 && len(lasts) > 0 {
					// It ends its program first. The agent can have begun another one in it by then.
					lasts[len(lasts)-1]()
					again, cut, ends = true, true, 0
				}
			case 14:
				fell = true
				y.fall(rapid.IntRange(1, 20).Draw(rt, "lines"))
				c.drop()
				c.connect()
				steps = []step{harnesstest.Say(last)}
			case 15, 16:
				gone := rapid.Bool().Draw(rt, "it is gone")
				if gone {
					c.drop()
				}
				y.move(y.pcs[1-slices.Index(y.pcs, c)])
				if again, cut = true, true; gone {
					time.Sleep(ms("gone", 0, 5, 20))
					c.connect()
				}
			case 17:
				if garbled := rapid.IntRange(0, 3).Draw(rt, "garbled") == 0; c.saved == nil && !garbled {
					c.now.s.Close()
					c.save()
					c.drop()
				} else {
					c.kill()
					if garbled {
						c.lose([]byte("this is no database"))
					} else {
						// A computer does not go on meanwhile.
						for _, last := range c.lasts {
							last()
						}
						c.lose(c.saved)
					}
					again, cut, twice = true, true, true
				}
				c.boot()
			case 18:
				if breaks--; breaks >= 0 {
					c.unplug()
				}
			case 19, 20:
				faults := rapid.SliceOfN(rapid.SampledFrom([]string{"500", "503", "cut", "half", "late"}), 1, 4).Draw(rt, "faults")
				late := ms("late", 1, 5, 20)
				y.mu.Lock()
				y.faults, y.late = faults, func() { time.Sleep(late) }
				y.mu.Unlock()
			}
			if len(steps) > 0 {
				want = append(want, last)
				y.say(&pb.AgentItem{Id: id, From: "human", Text: harnesstest.Script(steps...)})
			}
			for end := time.Now().Add(ms("wait", 0, 0, 1, 2, 4, 8, 40)); time.Now().Before(end); time.Sleep(time.Millisecond) {
				y.quiet()
			}
		}
		y.settle()
		here := y.here()
		y.end()

		if y.failed != "" {
			rt.Errorf("it gave up: %s", y.failed)
		}
		if s := y.newest(); s != nil && here != nil && slices.ContainsFunc(s.marks, func(m string) bool { return !slices.Contains(here, m) }) {
			rt.Errorf("the last folder has %q, and the project side %q", here, s.marks)
		}
		words, by := y.words()
		for p, said := range y.said {
			// The last words of one that was ended are lost.
			if got := by[p]; !twice && !slices.Equal(got, said) && (!cut && !stops || len(got) > len(said) || !slices.Equal(got, said[:len(got)])) {
				rt.Errorf("%s said %q, and the project has %q", p, said, got)
			}
		}
		at := -1
		for _, last := range want {
			first := slices.Index(words, last)
			if twice && fell {
				at = -1
			}
			// A program that ends in the middle of a turn has the next one do all of it again.
			if first <= at || !again && slices.Contains(words[first+1:], last) {
				rt.Errorf("%q is not there once and in its place", last)
			}
			at = first
		}
		for _, w := range words {
			if !stops && !cut && strings.HasPrefix(w, "call: ") && !strings.HasPrefix(w, "call: did ") {
				rt.Errorf("a call came to %q", w)
			}
		}
		if rt.Failed() {
			t.Logf("stops %v, again %v, cut %v in\n%s", stops, again, cut, y)
		}
	})
}

// Bug: a folder counted as kept when the answer to it came after the project side had lost it.
// Property: whenever the project side loses lines, and what was saved after them, and however late it answers, it has all
// that an agent wrote when the stay is over.
func TestAFolderThatIsLostIsSavedAgain(t *testing.T) {
	t.Parallel()
	v := newServer(t)
	rapid.Check(t, func(rt *rapid.T) {
		y := newStory(rt, v, quick, 1)
		ms := func(name string) time.Duration { return time.Duration(rapid.IntRange(0, 30).Draw(rt, name)) * time.Millisecond }
		y.fault(slices.Repeat([]string{"late"}, 100)...)
		y.late = func(late time.Duration) func() { return func() { time.Sleep(late) } }(ms("late"))
		y.at.now.s.cfg.Limits.Idle = 100_000 // a stay that is over brings nothing again
		last := rapid.IntRange(0, 2).Draw(rt, "last")
		for n := range last + 1 {
			y.say(message(fmt.Sprintf("i%d", n), write(fmt.Sprint(n))))
			time.Sleep(ms("works"))
			y.fall(rapid.IntRange(1, 9).Draw(rt, "lines"))
			y.at.drop()
			y.at.connect()
		}
		y.until(fmt.Sprintf("wrote %d", last))
		time.Sleep(ms("rests"))
		y.pause()
		y.settle()
		y.end()
	})
}
