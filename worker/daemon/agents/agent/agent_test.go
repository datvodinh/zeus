package agent

import (
	"slices"
	"strings"
	"testing"
)

const never = 24 * 60 * minute

func inTurn(b *bench) {
	b.t.Helper()
	b.say(person("m1", "one"))
	b.given()
}

// Each thing that an agent waits for has its own time to come, and what happens when it does not.
func TestNobodyWaitsForever(t *testing.T) {
	for _, c := range []struct {
		what  string
		until func(b *bench)
		takes int64
		then  Verb // "" when it goes on waiting
	}{
		{"a program that does not start", func(b *bench) {
			inTurn(b)
			b.wait(minute)
			b.hear(over("exit status 1"))
			b.next(Start)
		}, Usual.Start, Kill},
		{"a turn without a word", inTurn, Usual.Quiet, Kill},
		{"a turn that comes after a while and does not begin", func(b *bench) {
			inTurn(b)
			b.hear(says("m:1", "done"), ends("completed", 5), state("idle"))
			b.wait(Usual.Idle - minute)
			b.say(person("m2", "two"))
			b.next(Send)
		}, Usual.Quiet, Kill},
		{"a turn that says something now and then", func(b *bench) {
			inTurn(b)
			b.wait(Usual.Quiet - minute)
			b.hear(says("m:1", "hm"))
		}, Usual.Quiet, Kill},
		{"a step that runs", func(b *bench) { inTurn(b); b.hear(runs("t:1", "in_progress", "make", "")) }, Usual.Step, Kill},
		{"a step that is over", func(b *bench) {
			inTurn(b)
			b.hear(runs("t:1", "in_progress", "make", ""), runs("t:1", "completed", "make", "ok"))
		}, Usual.Quiet, Kill},
		{"a turn that goes on after a step was cut off", func(b *bench) {
			inTurn(b)
			b.hear(runs("t:1", "in_progress", "make", ""), over("exit status 1"))
			b.given()
		}, Usual.Quiet, Kill},
		{"a turn that goes on after a call was cut off", func(b *bench) {
			inTurn(b)
			b.hear(Record{Call: &Call{ID: "c1", Tool: "wait_for"}}, over("exit status 1"))
			b.given()
		}, Usual.Quiet, Kill},
		{"a turn after one with a call that had no answer", func(b *bench) {
			inTurn(b)
			b.hear(Record{Call: &Call{ID: "c1", Tool: "wait_for"}}, ends("completed", 5), state("idle"))
			b.say(person("m2", "two"))
			b.given()
		}, Usual.Quiet, Kill},
		{"a call that waits for us", func(b *bench) {
			inTurn(b)
			b.hear(Record{Call: &Call{ID: "c1", Tool: "wait_for"}})
		}, never, ""},
		{"a question that waits for the person", func(b *bench) { inTurn(b); b.hear(Record{Ask: "a1"}) }, never, ""},
		{"a question that was answered", func(b *bench) { inTurn(b); b.hear(Record{Ask: "a1"}, Record{Asked: "a1"}) }, Usual.Quiet, Kill},
		{"a turn that does not stop", func(b *bench) {
			inTurn(b)
			b.wait(minute)
			b.say(Item{ID: "s1", Do: Stop, From: Human})
			b.next(Interrupt)
		}, Usual.Cut, Kill},
		{"a program that does not end", func(b *bench) { inTurn(b); b.wait(never); b.next(Kill) }, Usual.End, Shut},
		{"a text that nobody read before the turn was over", func(b *bench) {
			inTurn(b)
			b.say(person("m2", "two"))
			b.next(Send)
			b.hear(says("m:1", "done"), ends("completed", 5), state("idle"))
		}, Usual.Hand, Kill},
		{"a text that nobody read before the daemon was replaced", func(b *bench) {
			inTurn(b)
			b.say(person("m2", "two"))
			o := b.next(Send)
			b.hear(says("m:1", "done"), ends("completed", 5), state("idle"))
			b.load()
			b.must(b.a.Found("box1", nil, []string{o.ID}))
		}, Usual.Hand, Kill},
		{"a project side that does not say to the next daemon what waits", func(b *bench) {
			inTurn(b)
			b.load()
			b.must(b.a.Lost("box1", "this machine was started again"))
			b.ready()
		}, Usual.Word, Start},
		{"nothing to do", func(b *bench) {
			inTurn(b)
			b.wait(Usual.Idle + minute)
			b.hear(says("m:1", "done"), ends("completed", 5), state("idle"))
		}, Usual.Idle, Kill},
		{"nothing to do, and the program is over", func(b *bench) {
			inTurn(b)
			b.hear(says("m:1", "done"), ends("completed", 5), state("idle"))
			b.wait(minute)
			b.hear(over(""))
		}, 0, Shut},
		{"a result that is still to come, and the program is over", func(b *bench) {
			inTurn(b)
			b.hear(Record{Call: &Call{ID: "c1", Tool: "wait_for"}}, over("exit status 1"))
			b.given()
			b.hear(says("m:1", "I wait for it"), ends("completed", 5), state("idle"))
			b.wait(minute)
			b.hear(over(""))
		}, Usual.Idle - minute, Shut},
	} {
		t.Run(c.what, func(t *testing.T) {
			b := newBench(t, "claude-code")
			c.until(b)
			if took := b.wait(never); took != c.takes {
				t.Errorf("it waits for %d ms, not %d", took, c.takes)
			}
			if c.then != "" {
				b.next(c.then)
			}
		})
	}
	t.Run("a person who changes how long it may have nothing to do", func(t *testing.T) {
		b := newBench(t, "claude-code")
		var may int64
		b.opt.Idle = func() int64 { return may }
		for id, c := range map[string]struct{ before, inTurn, later int64 }{
			"m1": {30 * minute, 5 * minute, minute}, "m2": {5 * minute, 30 * minute, 60 * minute},
		} {
			may = c.before
			b.stay("A", "claude-code")
			b.say(person(id, "one"))
			b.given()
			may = c.inTurn
			b.wait(1)
			b.hear(says("m:1", "done"), ends("completed", 5), state("idle"))
			may = c.later
			if took := b.wait(never); took != c.inTurn {
				t.Errorf("it waits for %d ms, not %d", took, c.inTurn)
			}
		}
	})
	t.Run("a computer that slept", func(t *testing.T) {
		b := newBench(t, "claude-code")
		inTurn(b)
		b.must(b.a.Tick(8 * 60 * minute))
		if len(b.orders) > 0 {
			t.Errorf("the program is told %+v, and had no time to say anything", b.orders)
		}
	})
}

// A program that comes to nothing is replaced, and each time later. After some of them the agent has failed and says why.
func TestAProgramThatDoesNotWorkIsNotForever(t *testing.T) {
	dies := func(why string) func(b *bench) {
		return func(b *bench) { b.hear(over(why)) }
	}
	for _, c := range []struct {
		what   string
		happen func(b *bench) // to each program
		starts int
		why    string
	}{
		{"it does not start", func(b *bench) { b.next(Start); b.hear(over("no such file")) }, MaxBlanks, "could not start claude-code: no such file"},
		{"it is silent from the start", func(b *bench) {
			b.next(Start)
			b.wait(never)
			b.next(Kill)
			b.hear(over("killed"))
		}, MaxBlanks, "could not start claude-code: it did not start"},
		{"it ends before a word", func(b *bench) { b.given(); dies("exit status 1")(b) }, MaxBlanks, "could not start claude-code: exit status 1"},
		{"it does not take its turn", func(b *bench) {
			b.up()
			b.hear(Record{Did: b.next(Send).ID, Err: "broken pipe"})
			b.next(Kill)
			dies("killed")(b)
		}, MaxBlanks, "could not start claude-code: broken pipe"},
		{"it dies of its work", func(b *bench) {
			b.given()
			b.hear(says("m:1", "I will run it"))
			dies("signal: killed")(b)
		}, MaxCuts, "claude-code ended 6 times in one turn: signal: killed"},
		{"its keeper is killed", func(b *bench) {
			b.given()
			b.hear(says("m:1", "I will run it"))
			b.orders = nil
			b.must(b.a.Lost(b.a.box, "its keeper is gone"))
		}, MaxCuts, "claude-code ended 6 times in one turn: its keeper is gone"},
	} {
		t.Run(c.what, func(t *testing.T) {
			b := newBench(t, "claude-code")
			b.say(person("m1", "one"))
			starts, last := 0, int64(0)
			for b.a.s.Left == "" && starts < 20 {
				if took := b.wait(never); took < last {
					t.Errorf("program %d comes after %d ms, the one before came after %d", starts+1, took, last)
				} else {
					last = took
				}
				if b.a.s.Left == "" {
					starts++
					c.happen(b)
				}
			}
			if starts != c.starts || b.a.s.Left != Failed || b.a.s.Reason != c.why {
				t.Errorf("%d programs, then %q: %s", starts, b.a.s.Left, b.a.s.Reason)
			}
			if last == 0 || last > minute {
				t.Errorf("the last one came after %d ms", last)
			}
		})
	}
	t.Run("there is no room for it", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		b.must(b.a.Ready("", "no space left on device"))
		if b.a.s.Left != Failed || b.a.s.Reason != "could not start claude-code: no space left on device" {
			t.Errorf("%q: %s", b.a.s.Left, b.a.s.Reason)
		}
	})
	t.Run("another computer or agent tries it again", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		for range MaxBlanks {
			b.wait(never)
			b.next(Start)
			b.hear(over("no such file"))
		}
		b.stay("B", "claude-code")
		for range MaxCuts {
			b.wait(never)
			b.given()
			b.hear(says("m:1", "I will run it"), over("signal: killed"))
		}
		b.stay("B", "codex")
		b.wait(never)
		b.next(Start)
	})
	t.Run("without its session, in case that is the cause", func(t *testing.T) {
		b := newBench(t, "claude-code")
		inTurn(b)
		b.hear(says("m:1", "I begin"), over("exit status 1"))
		if o := b.next(Start); o.Session != "session-claude-code" {
			t.Errorf("the second program goes on with session %q", o.Session)
		}
		b.hear(over("exit status 1"))
		b.wait(minute)
		if o := b.next(Start); o.Session != "" {
			t.Errorf("the third program goes on with session %q", o.Session)
		}
	})
	for from, tries := range map[From]int{Human: 3 * MaxBlanks, Coordinator: 3 * MaxBlanks, Peer: 3 * MaxBlanks, System: MaxBlanks} {
		t.Run("there is something from the "+string(from)+" in between", func(t *testing.T) {
			b := newBench(t, "claude-code")
			b.say(person("m1", "one"))
			starts := 0
			for ; b.a.s.Left == "" && starts < 3*MaxBlanks; starts++ {
				b.wait(never)
				b.next(Start)
				b.hear(over("no such file"))
				if starts%2 == 1 {
					b.say(Item{ID: strings.Repeat("n", starts), From: from, Text: "try again"})
				}
			}
			if starts != tries {
				t.Errorf("it gives up after %d programs, not %d", starts, tries)
			}
		})
	}
	t.Run("a turn without a word", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		b.given()
		b.hear(ends("completed", 0), state("idle"))
		if l := b.last(KindEnd); l.Outcome != Empty || l.Event != nil || !l.More {
			t.Errorf("the first one ends with %+v", l)
		}
		b.given()
		b.hear(ends("completed", 0), state("idle"))
		if l := b.last(KindEnd); l.Outcome != Failed || l.Event.GetTurnEnd().GetReason() != "error" || l.More {
			t.Errorf("the second one ends with %+v", l)
		}
		b.wait(Usual.Idle - minute)
		if len(b.orders) > 0 {
			t.Errorf("it goes on by itself: %+v", b.orders)
		}
	})
}

func (b *bench) last(kind Kind) Line {
	k := len(b.d.lines) - 1
	for ; b.d.lines[k].Kind != kind; k-- {
	}
	return b.d.lines[k]
}

// Whatever ends a turn before its time, the next one takes what it had taken, in the same order, and then what is new.
// Only a stop drops it.
func TestWhatWasOpenStaysOpen(t *testing.T) {
	leaves := func(b *bench, why string) {
		b.must(b.a.Over(why))
		b.next(Kill)
		b.hear(over("killed"))
		b.next(Shut)
	}
	for _, c := range []struct {
		what    string
		cut     func(b *bench)
		resumes func(b *bench)
		takes   []string
	}{
		{"the program dies", func(b *bench) { b.hear(over("exit status 1")) }, nil, []string{"m1", "m2", "m3"}},
		{"the keeper is killed", func(b *bench) { b.must(b.a.Lost(b.a.box, "its keeper is gone")) }, nil, []string{"m1", "m2", "m3"}},
		{"the computer restarts", func(b *bench) {
			b.load()
			b.must(b.a.Lost("box1", "its computer was restarted"))
			b.must(b.a.Stored(b.d.stored))
		}, nil, []string{"m1", "m2", "m3"}},
		{"a pause", func(b *bench) { leaves(b, "paused") }, func(b *bench) { b.stay("A", "claude-code") }, []string{"m1", "m2", "m3"}},
		{"another agent", func(b *bench) { leaves(b, "another agent takes over") }, func(b *bench) { b.stay("A", "codex") }, []string{"m1", "m2", "m3"}},
		{"another computer", func(b *bench) { b.stay("B", "claude-code") }, nil, []string{"m1", "m2", "m3"}},
		{"a limit", func(b *bench) {
			b.hear(ends("limited", 0), state("idle"))
			leaves(b, "limit")
		}, func(b *bench) { b.stay("A", "claude-code") }, []string{"m1", "m2", "m3"}},
		{"an error", func(b *bench) { b.hear(ends("error", 0), state("idle")) }, nil, []string{"m1", "m2", "m3"}},
		{"an error, and then a stop", func(b *bench) {
			b.hear(ends("error", 0), state("idle"))
			b.say(Item{ID: "s1", Do: Stop, From: Human})
		}, nil, []string{"m3"}},
		{"a turn without a word", func(b *bench) {
			b.hear(over("exit status 1"))
			b.given()
			b.hear(ends("completed", 0), state("idle"))
		}, nil, []string{"m1", "m2"}},
		{"a stop", func(b *bench) {
			b.say(Item{ID: "s1", Do: Stop, From: Human})
			b.next(Interrupt)
			b.hear(ends("interrupted", 3), state("idle"))
		}, nil, []string{"m3"}},
		{"a stop at the moment the limit is reached", func(b *bench) {
			b.say(Item{ID: "s1", Do: Stop, From: Human})
			b.next(Interrupt)
			b.hear(ends("limited", 0), state("idle"))
		}, nil, []string{"m3"}},
		{"a stop while no program runs", func(b *bench) {
			b.hear(over("exit status 1"))
			b.next(Start)
			b.say(Item{ID: "s1", Do: Stop, From: Human})
			b.hear(Record{Did: "start:st1.p2"})
		}, nil, []string{"m3"}},
		{"a message that wants to be first", func(b *bench) {
			b.say(Item{ID: "m4", From: Human, Text: "four", Now: true})
			b.next(Interrupt)
			b.hear(ends("interrupted", 3), state("idle"))
		}, nil, []string{"m4"}},
	} {
		t.Run(c.what, func(t *testing.T) {
			b := newBench(t, "claude-code")
			b.say(person("m1", "one"), person("m2", "two"))
			b.given()
			b.hear(says("m:1", "I start with the first"))
			c.cut(b)
			if c.resumes != nil {
				if b.wait(never); len(b.orders) > 0 {
					t.Errorf("before that it is told %+v", b.orders)
				}
				c.resumes(b)
			}
			b.say(person("m3", "three"))
			b.wait(minute)
			b.given()
			if !slices.Equal(b.taken(), c.takes) {
				t.Errorf("the next turn takes %v, not %v", b.taken(), c.takes)
			}
		})
	}
	t.Run("a failure rests until somebody speaks", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		b.given()
		b.hear(ends("error", 0), state("idle"))
		if b.wait(Usual.Idle - minute); len(b.orders) > 0 {
			t.Errorf("it goes on by itself: %+v", b.orders)
		}
		b.say(Item{ID: "g1", Do: GoOn, From: Human})
		if b.next(Send); !slices.Equal(b.taken(), []string{"m1", "g1"}) {
			t.Errorf("a retry takes %v", b.taken())
		}
	})
	t.Run("a result that is still to come", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		b.given()
		b.hear(Record{Call: &Call{ID: "c1", Tool: "wait_for"}}, Record{Call: &Call{ID: "c2", Tool: "wait_for"}})
		b.must(b.a.Answered("c2", Answer{Text: "It is over."}))
		b.hear(over("exit status 1"))
		b.given()
		b.hear(Record{Call: &Call{ID: "c3", Tool: "wait_for"}}, says("m:1", "I wait for it"), ends("completed", 5), state("idle"))
		if l := b.last(KindEnd); !slices.Equal(l.Waits, []string{"c1"}) || l.More {
			t.Errorf("at its end the turn waits for %v", l.Waits)
		}
		b.wait(never)
		b.next(Kill)
		b.hear(over("killed"))
		b.must(b.a.Answered("c1", Answer{Text: "It is over."}))
		b.stay("B", "codex")
		b.calls = nil
		b.must(b.a.Online())
		if len(b.calls) != 1 || b.calls[0].ID != "c1" || !b.calls[0].Old {
			t.Fatalf("the next stay asks for %+v", b.calls)
		}
		b.must(b.a.Answered("c1", Answer{Text: "It is over."}))
		if b.given(); !slices.Equal(b.taken(), []string{lateID("c1")}) {
			t.Errorf("the next turn takes %v", b.taken())
		}
	})
	t.Run("what a stop dropped is not in the program's hands", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		b.given()
		b.say(person("m2", "two"))
		b.next(Send)
		b.hear(says("m:1", "done"), ends("completed", 5), state("idle"))
		b.say(Item{ID: "s1", Do: Stop, From: Human})
		b.next(Kill)
	})
	t.Run("a resolved agent has nothing left", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		b.given()
		b.say(person("m2", "two"), Item{ID: "s1", Do: Settle, From: Human})
		b.orders = nil
		b.hear(ends("interrupted", 3), state("idle"))
		if s := b.a.s; s.busy() {
			t.Errorf("open %+v, waiting %+v", s.Open, s.Waiting)
		}
	})
}
