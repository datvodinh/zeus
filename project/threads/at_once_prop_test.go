//go:build integration

package threads_test

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// aPersons are the steps of a story that a person takes. In the ones that are apart the project's side has no part.
var (
	aPersons = []string{"write", "steer", "stop", "pause", "resume", "retry", "resolve", "reopen", "model", "agent"}
	apart    = []string{"hear", "work", "away", "new disk", "a minute", "cannot begin", "idle", "restart"}
)

// Bug: a thread that you wrote to, paused, resolved or gave to another agent in the moment its computer was given up
// stayed "working" with nobody at work, or went on although you had resolved it.
// Property: what is so after one step after the other is so as well when a person and a computer do something at once.
func TestAPersonAndAComputerAtOnce(t *testing.T) {
	computer := []string{"post", "post", "beat", "back", "given up"}
	stories(t, func(s *story, steps map[string]func() func()) map[string]func() {
		more := map[string]func(){}
		for k := range 2 * len(aPersons) {
			more[fmt.Sprintf("at once %d", k)] = func() {
				two := []string{aPersons[k%len(aPersons)], computer[s.one("computer's", len(computer))]}
				if s.one("order", 2) == 0 {
					slices.Reverse(two)
				}
				first, second := steps[two[0]](), steps[two[1]]()
				s.w.hook.Before(1+s.one("query", 30), second, first)
			}
		}
		return more
	})
}

// Bug: a thread that was resolved while its agent wrote a line stayed "At work" in the apps' lists: the line had the
// later time.
// Property: whatever you do with a thread in the moment its agent brings a line, the apps have it as it is then.
func TestALineInTheMomentOfAnAct(t *testing.T) {
	begin := storyWorld(t)
	rapid.Check(t, func(rt *rapid.T) {
		s := begin(rt)
		defer s.resolve()
		s.stands()["works"]()
		c := s.at(s.w.activeRun(s.thread).MachineID.String)
		c.say("One more.")
		act := s.steps()[aPersons[s.one("act", len(aPersons))]]()
		s.w.hook.Before(1+s.one("query", 25), func() { c.post(1000, true) }, act)
		s.apps()
	})
}

// Bug: when the project's side was stopped in the middle of a move, or of a message, the thread stayed "working" with
// nobody at work, or the message waited for the next one.
// Property: whenever in a step the project's side is stopped, once there is another one everything goes on.
func TestTheProjectsSideIsStoppedInTheMiddle(t *testing.T) {
	stories(t, func(s *story, steps map[string]func() func()) map[string]func() {
		more := map[string]func(){}
		for name, step := range steps {
			if slices.Contains(apart, name) {
				continue
			}
			more[name+", a query fails"] = func() {
				do := step()
				s.w.hook.Break(1+s.one("query", 30), do)
				s.cut = true
				s.w.side.Hub.ShowThreads(s.w.ctx)
				s.w.side.Hub.PlaceStrays(s.w.ctx)
				for _, c := range s.cs {
					s.beat(c)
				}
			}
			more[name+", stopped"] = func() {
				do := step()
				s.w.stopped(1+s.one("query", 30), do)
				s.cut = true
				s.again()
				if k := s.one("a person is first", 2*len(aPersons)); k < len(aPersons) {
					steps[aPersons[k]]()()
				}
				s.w.side.Hub.ShowThreads(s.w.ctx)
				s.w.side.Hub.PlaceStrays(s.w.ctx)
				for _, c := range s.cs {
					s.beat(c)
				}
			}
		}
		return more
	})
}

// Property: the same for any two steps, wherever in the one the other comes and however the thread stands then. The stories
// are short, so that all of it comes up.
func TestTwoThingsAtOnce(t *testing.T) {
	begin := storyWorld(t)
	rapid.Check(t, func(rt *rapid.T) {
		s := begin(rt)
		defer s.resolve()
		s.handed()
		stands := s.stands()
		stands[s.name("the thread", maps.Keys(stands))]()
		s.check()
		s.handed()
		steps := s.steps()
		maps.DeleteFunc(steps, func(name string, _ func() func()) bool { return slices.Contains(apart, name) })
		first, second := steps[s.name("first", maps.Keys(steps))](), steps[s.name("second", maps.Keys(steps))]()
		s.w.hook.Before(1+min(s.one("query", 30), s.one("or query", 30)), second, first)
		s.check()
		s.handed()
		s.end()
	})
}

// Bug: a thread that was resolved before its agent had begun, and opened again, did what it was for by itself.
// Property: whatever happened in a thread before you resolved it, once it is opened again nothing goes on in it before
// somebody says something.
func TestAnOpenedThreadWaitsForYou(t *testing.T) {
	begin := storyWorld(t)
	rapid.Check(t, func(rt *rapid.T) {
		s := begin(rt)
		defer s.resolve()
		if stands := s.stands(); s.one("begun", 4) > 0 {
			stands[s.name("the thread", maps.Keys(stands))]()
		}
		steps := s.steps()
		for range s.one("steps", 4) {
			steps[s.name("step", maps.Keys(steps))]()()
		}
		s.resolve()
		runs := len(s.w.runs(s.thread))
		if err := s.w.side.Hub.Act(s.w.ctx, s.thread, "reopen"); err != nil {
			rt.Fatal(err)
		}
		for range 2 {
			s.w.side.Hub.PlaceStrays(s.w.ctx)
			s.w.calm(s.cs...)
		}
		if th := s.w.thread(s.thread); th.State != "working" || th.InTurn || len(s.w.runs(s.thread)) != runs {
			s.fail("it goes on by itself")
		}
		s.write(false)
		s.end()
	})
}

func (s *story) name(of string, all iter.Seq[string]) string {
	names := slices.Sorted(all)
	return names[s.one(of, len(names))]
}

// stands are the ways a thread can stand, each with what happens until then. Its computer may not have said so yet.
func (s *story) stands() map[string]func() {
	told := func(c *pc) {
		if s.one("told", 3) > 0 {
			c.post(1000, true)
		}
	}
	works := func() *pc {
		c := s.at(s.w.activeRun(s.thread).MachineID.String)
		for c.hear() {
		}
		c.say("I am at it.")
		c.post(1000, true)
		return c
	}
	ends := func(how string) func() {
		return func() {
			c := works()
			c.end(how)
			told(c)
		}
	}
	act := func(what string) { _ = s.w.side.Hub.Act(s.w.ctx, s.thread, what) }
	return map[string]func(){
		"has just begun": func() {},
		"works":          func() { c := works(); c.say("Still."); told(c) },
		"rests":          ends("done"),
		"failed":         ends("failed"),
		"at its limit":   ends("limited"),
		"has no run":     func() { c := works(); c.end("done"); c.leave(""); c.post(1000, true); told(c) },
		"paused":         func() { told(works()); act("pause") },
		"resolved":       func() { told(works()); act("resolve") },
		"written to":     func() { c := works(); c.end("done"); c.away(); s.write(false); c.back() },
		"given up": func() {
			c := works()
			c.say("Still.")
			s.w.side.MachineLost(s.w.ctx, c.id, "it may have no threads any more")
		},
		"its computer is away": func() { works().away() },
		"no computer is there": func() {
			for _, c := range s.cs {
				c.away()
				s.w.side.MachineLost(s.w.ctx, c.id, "the machine went offline")
			}
		},
	}
}
