package agent

import (
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// A folder is to be saved after what an agent did in it, as soon as its turn is over or its stay is.
func TestWhatAFolderIsSavedAfter(t *testing.T) {
	done := func(b *bench) {
		begins(b)
		b.hear(says("m:2", "done"), ends("completed", 5), state("idle"))
	}
	left := func(b *bench) {
		b.must(b.a.Over("moved"))
		b.next(Kill)
		b.hear(over("killed"))
	}
	for _, c := range []struct {
		what  string
		until func(b *bench)
		after string // that was said last, "" for nothing
	}{
		{"nothing was done", func(b *bench) { b.say(person("m1", "one")) }, ""},
		{"a turn runs", begins, ""},
		{"a turn is over", done, "done"},
		{"nothing was done in the next one", func(b *bench) {
			done(b)
			b.say(person("m2", "two"))
			b.given()
			b.hear(ends("completed", 0), state("idle"))
		}, "done"},
		{"the next one runs", func(b *bench) {
			done(b)
			b.say(person("m2", "two"))
			b.given()
			b.hear(says("m:3", "more"))
		}, "done"},
		{"a turn failed", func(b *bench) { begins(b); b.hear(ends("error", 5), state("idle")) }, "I begin"},
		{"a turn was cut off", func(b *bench) { begins(b); b.hear(over("signal: killed")) }, ""},
		{"it was stopped before the next program", func(b *bench) {
			begins(b)
			b.hear(over("signal: killed"))
			b.say(Item{ID: "s1", Do: Stop, From: Human})
		}, "I begin"},
		{"it left in the middle of a turn", func(b *bench) { begins(b); left(b) }, "I begin"},
		{"it left between two turns", func(b *bench) { done(b); left(b) }, "done"},
		{"it left before it did anything", func(b *bench) { inTurn(b); left(b) }, ""},
		{"the next stay here goes on with its turn", func(b *bench) { begins(b); left(b); b.stay("A", "codex") }, ""},
		{"the next stay here is over before it did anything", func(b *bench) {
			begins(b)
			left(b)
			b.stay("A", "codex")
			b.must(b.a.Over("paused"))
		}, "I begin"},
		{"it came from another computer", func(b *bench) { done(b); left(b); b.stay("B", "claude-code") }, ""},
		{"it leaves this one too, and did nothing here", func(b *bench) {
			begins(b)
			left(b)
			b.stay("B", "claude-code")
			b.must(b.a.Over("paused"))
		}, ""},
	} {
		t.Run(c.what, func(t *testing.T) {
			b := newBench(t, "claude-code")
			c.until(b)
			after := ""
			if n := b.a.s.Work(); n > 0 {
				after = b.d.lines[n-1].Event.GetAgentMessage().GetText()
			}
			if after != c.after {
				t.Errorf("it is saved after %q, not %q", after, c.after)
			}
		})
	}
	t.Run("the computer that did it has it all along", func(t *testing.T) {
		b := newBench(t, "claude-code")
		done(b)
		left(b)
		lacks := []bool{b.a.s.Lacks(0)}
		for _, computer := range []string{"B", "A"} {
			b.stay(computer, "claude-code")
			lacks = append(lacks, b.a.s.Lacks(0))
			b.must(b.a.Over("paused"))
		}
		if want := []bool{false, true, false}; !slices.Equal(lacks, want) {
			t.Errorf("a folder that was never saved lacks something: %v, not %v", lacks, want)
		}
	})
}

// does: a program said or did something in a line.
func does(l *Line) bool {
	ev := l.Event
	return l.Kind == KindCall || l.Kind == KindEvent && l.Program != "" &&
		(ev.GetAgentMessage().GetText()+ev.GetThought().GetText() != "" || ev.GetPlan() != nil || ev.GetToolCall() != nil)
}

// Property: when each folder is saved after every line that the journal names, nothing that was done until the last turn
// or stay was over is missing where the agent comes next. When a save is lost, the agent is told so there, unless it
// knows, and never without a reason.
func TestNothingDoneIsLeftBehind(t *testing.T) {
	stories, saves := drawStory(30), rapid.SliceOfN(rapid.Bool(), 1, 5)
	rapid.Check(t, func(t *rapid.T) {
		log := happens(t, stories.Draw(t, "story")).side.log
		lost := saves.Draw(t, "lost saves")
		s := NewState()
		var all, safe []uint64           // the lines in which something was done, and those whose work the next folder has to have
		over, told := 0, 0               // so many are of turns that are over, and of so many the agent knows whether they are lost
		folders := map[string][]uint64{} // the lines whose work each has
		var saved struct {
			on    string
			after uint64
			has   []uint64
		}
		tried, n := map[string]uint64{}, 0
		for k := range log {
			l := &log[k]
			was := s.Computer
			s.Read(l)
			on := s.Computer
			lacks := func(some []uint64) bool {
				return slices.ContainsFunc(some, func(n uint64) bool { return !slices.Contains(folders[on], n) })
			}
			switch {
			case l.Kind == KindStay && on != was:
				from := uint64(0)
				if saved.on != on {
					folders[on], from = slices.Clone(saved.has), saved.after
				}
				if is := s.Lacks(from); is && !lacks(all[:over]) || !is && lacks(all[min(told, over):over]) {
					t.Fatalf("line %d: %s has %v of %v, saved after %d, and it lacks something: %v (%+v)", l.N, on, folders[on], all, from, s.Lacks(from), s.Ended)
				}
				if !slices.Contains(lost, true) && lacks(safe) {
					t.Fatalf("line %d: %s has %v of %v", l.N, on, folders[on], safe)
				}
				told = len(all) // a turn that goes on is told that its files are older
			case does(l):
				all, folders[on] = append(all, l.N), append(folders[on], l.N)
			case l.Kind == KindEnd:
				over, safe = len(all), slices.Clone(folders[on])
			case l.Kind == KindLeft:
				safe = slices.Clone(folders[on])
			}
			if after := s.Work(); after > tried[on] {
				tried[on] = after
				if n++; !lost[n%len(lost)] {
					saved.on, saved.after, saved.has = on, after, slices.Clone(folders[on])
				}
			}
		}
	})
}
