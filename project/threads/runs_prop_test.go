//go:build integration

package threads_test

import (
	"cmp"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/common/text"
)

// Bug: an answer comes in pieces, and every list said the first one for good: "Red is". Of a long one the coordinator
// heard only the end. Property: however an answer is cut and its thread comes to rest, also before the rest of it is
// here, the lists say its first line, and all of it is what the run came to.
func TestAThreadSaysTheFirstLineOfItsAnswer(t *testing.T) {
	begin := storyWorld(t)
	rapid.Check(t, func(rt *rapid.T) {
		s := begin(rt)
		defer s.resolve()
		c := s.at(s.w.activeRun(s.thread).MachineID.String)
		for c.hear() {
		}
		post := func() {
			for most := rapid.SampledFrom([]int{100, 1000}).Draw(rt, "at once"); c.stored < len(c.log); {
				if c.post(most, true); c.finished && c.stored < len(c.log) {
					rt.Fatal("nobody takes its lines")
				}
			}
		}
		for range s.one("steps before it", 3) {
			c.say("Let me look.")
			c.step()
		}
		if c.mind().turn && s.one("and then begins by itself", 2) == 0 {
			c.end("done")
		}
		post()
		was := s.w.thread(s.thread).Latest
		words := rapid.SliceOfN(rapid.SampledFrom([]string{"Red", " is", " ", "\n", " **the**", "ề", " `color`."}), 1, 12).Draw(rt, "words")
		pieces := slices.Repeat(words, rapid.SampledFrom([]int{1, 5, 90}).Draw(rt, "times"))
		how := rapid.SampledFrom([]string{"done", "failed", "limited", "pause", "resolve"}).Draw(rt, "how")
		mine := how == "pause" || how == "resolve"
		late := mine && s.one("away", 2) == 0
		c.say(pieces[0])
		if late {
			post()
			c.away()
		}
		for _, p := range pieces[1:] {
			c.more(p)
		}
		if late {
			c.step()
		} else {
			post()
		}
		if is := s.w.thread(s.thread).Latest; is != was {
			rt.Fatalf("while it writes the thread says %q, and before that %q", is, was)
		}
		if mine {
			if err := s.w.side.Hub.Act(s.w.ctx, s.thread, how); err != nil {
				rt.Fatal(err)
			}
		} else {
			c.end(how)
		}
		c.back()
		post()
		answer := strings.TrimSpace(strings.Join(pieces, ""))
		if r := s.w.run(c.run); !late && r.Summary != answer {
			rt.Fatalf("the run came to %q\nwant %q", r.Summary, answer)
		}
		first, _, _ := strings.Cut(answer, "\n")
		want := cmp.Or(text.OneLine(first, 140), was)
		if th := s.w.thread(s.thread); th.InTurn || th.Latest != want {
			rt.Fatalf("the thread is %s, in a turn %v, and says %q\nwant %q", th.State, th.InTurn, th.Latest, want)
		}
		s.apps()
		c.leave("") // a program that has nothing to do ends by itself after a while
		post()
		s.apps()
	})
}
