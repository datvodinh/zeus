package agent

import (
	"reflect"
	"strings"
	"testing"
)

// begins is an agent in the middle of its first turn.
func begins(b *bench) {
	b.t.Helper()
	inTurn(b)
	b.hear(says("m:1", "I begin"))
}

// A daemon can end between any two things that it does. The next one gives the last order again, under the same id, since
// it may not have arrived, and nothing else.
func TestTheNextDaemonGoesOn(t *testing.T) {
	for _, c := range []struct {
		what  string
		until func(b *bench) Order
		waits []string
		over  string // the project side says this again
	}{
		{"a program was opened", func(b *bench) Order { b.say(person("m1", "one")); return b.next(Start) }, nil, ""},
		{"a turn was given", func(b *bench) Order { b.say(person("m1", "one")); b.up(); return b.next(Send) }, nil, ""},
		{"a text was handed over", func(b *bench) Order { begins(b); b.say(person("m2", "two")); return b.next(Send) }, nil, ""},
		{"a call was answered", func(b *bench) Order {
			begins(b)
			b.hear(Record{Call: &Call{ID: "c1", Tool: "do"}})
			b.must(b.a.Answered("c1", Answer{Text: "It is done."}))
			return b.next(Reply)
		}, []string{"c1"}, ""},
		{"a turn was stopped", func(b *bench) Order {
			begins(b)
			b.say(Item{ID: "s1", Do: Stop, From: Human})
			return b.next(Interrupt)
		}, nil, ""},
		{"a program was ended", func(b *bench) Order { begins(b); b.must(b.a.Over("paused")); return b.next(Kill) }, nil, "paused"},
		{"a stay was left", func(b *bench) Order {
			begins(b)
			b.must(b.a.Over("paused"))
			b.next(Kill)
			b.hear(over("killed"))
			return b.next(Shut)
		}, nil, "paused"},
	} {
		t.Run(c.what, func(t *testing.T) {
			b := newBench(t, "claude-code")
			last := c.until(b)
			b.load()
			b.must(b.a.Found("box1", c.waits, nil))
			if c.over != "" {
				b.must(b.a.Over(c.over))
			}
			if again := b.next(last.Do); !reflect.DeepEqual(again, last) {
				t.Errorf("it orders %+v, not %+v", again, last)
			}
			if len(b.orders) > 0 {
				t.Errorf("and then %+v", b.orders)
			}
		})
	}
	t.Run("it does nothing before it knows what is left of the box", func(t *testing.T) {
		b := newBench(t, "claude-code")
		begins(b)
		b.hear(ends("completed", 5), state("idle"))
		b.load()
		b.say(person("m2", "two"))
		b.must(b.a.Tick(nap))
		if len(b.orders) > 0 {
			t.Errorf("it orders %+v", b.orders)
		}
		b.must(b.a.Found("box1", nil, nil))
		b.next(Send)
	})
	t.Run("a box that comes after the stay is shut", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m1", "one"))
		b.must(b.a.Over("paused"))
		b.next(Shut)
	})
	t.Run("a record is heard once", func(t *testing.T) {
		b := newBench(t, "claude-code")
		begins(b)
		b.load()
		has := len(b.d.lines)
		r := says("m:1", "I begin")
		r.N, r.Program = b.rec, "st1.p1"
		b.must(b.a.Heard("box1", r))
		if r.N++; len(b.d.lines) != has {
			t.Errorf("it is heard again: %+v", b.last(KindEvent))
		}
		b.must(b.a.Heard("box1", r))
		if len(b.d.lines) != has+1 {
			t.Error("the next one is not heard")
		}
	})
	t.Run("only the program that is open is heard", func(t *testing.T) {
		b := newBench(t, "claude-code")
		begins(b)
		b.hear(over("exit status 1"))
		b.given()
		has := len(b.d.lines)
		r := says("m:9", "I am late")
		r.N, r.Program = b.rec+1, "st1.p1"
		b.must(b.a.Heard("box1", r))
		if len(b.d.lines) != has {
			t.Errorf("another one is: %+v", b.last(KindEvent))
		}
	})
	t.Run("only the box that it has can be lost", func(t *testing.T) {
		b := newBench(t, "claude-code")
		begins(b)
		b.must(b.a.Lost("box0", "it was shut"))
		if !b.a.s.Program.Open {
			t.Error("its program is taken for lost")
		}
	})
}

// What was said while there was no daemon is in the first turn of the program that the next one starts: in the middle of
// that turn not every harness would read it. Until the project side has told it only the box is made.
func TestWhatWasSaidMeanwhile(t *testing.T) {
	b := newBench(t, "codex")
	begins(b)
	b.load()
	b.must(b.a.Lost("box1", "this machine was started again"))
	b.ready()
	b.must(b.a.Tick(Usual.Word / 2))
	if len(b.orders) > 0 {
		t.Errorf("it does not wait: %+v", b.orders)
	}
	b.say(person("m2", "two"))
	b.must(b.a.Stored(b.d.stored))
	if text := b.given(); !strings.Contains(text, "one") || !strings.Contains(text, "two") {
		t.Errorf("the program is told %q", text)
	}
}
