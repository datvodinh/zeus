package agent

import (
	"strings"
	"testing"
)

// itsBench is that of a project's coordinator, in the first stay with a journal. session knows what was before.
func itsBench(t *testing.T, session string) *bench {
	t.Helper()
	b := newBench(t, "claude-code")
	b.d, b.opt.Coordinates, b.opt.Context = &disk{}, true, "The project is a trip."
	a, err := Begin(b.d, b, &b.opt, &Stay{ID: "st1", Computer: "A", Harness: "claude-code", Session: session}, b.past(nil))
	b.must(err)
	b.a = a
	return b
}

// A coordinator hears the context of its project first, and only when it has no session that knows the talk.
func TestACoordinatorHearsItsContext(t *testing.T) {
	const context = "The project is a trip.\n\n"
	first := func(b *bench) string {
		asks := person("m1", "We have 400 euros.")
		asks.Context = "The laptop is away." // which the context of the project says too
		b.say(asks)
		text := b.given()
		b.hear(says("m:1", "Noted."), ends("completed", 5), state("idle"))
		return text
	}
	t.Run("with no session", func(t *testing.T) {
		b := itsBench(t, "")
		if got := first(b); got != context+"We have 400 euros." {
			t.Errorf("it is told %q", got)
		}
		b.say(person("m2", "Plan it."))
		if got := b.given(); got != "Plan it." {
			t.Errorf("then it is told %q", got)
		}
	})
	t.Run("with the session that it had before it had a journal", func(t *testing.T) {
		b := itsBench(t, "before")
		b.say(person("m1", "We have 400 euros."))
		o := b.next(Start)
		if o.Session != "before" {
			t.Errorf("its program goes on with %q", o.Session)
		}
		b.hear(Record{Did: o.ID}, Record{Session: "before"})
		if got := b.given(); got != "We have 400 euros." {
			t.Errorf("it is told %q", got)
		}
	})
	t.Run("another harness has the context and the talk so far", func(t *testing.T) {
		b := itsBench(t, "before")
		first(b)
		b.stay("A", "codex")
		b.say(person("m2", "Plan it."))
		o := b.next(Start)
		if o.Session != "" {
			t.Errorf("its program goes on with %q", o.Session)
		}
		b.hear(Record{Did: o.ID}, Record{Session: "another"})
		got := b.given()
		if !strings.HasPrefix(got, context+noteOpen) || !strings.Contains(got, "We have 400 euros.") || !strings.Contains(got, "Noted.") {
			t.Errorf("it is told %q", got)
		}
	})
}

// A coordinator that has nothing to say to what it hears is done. It is not asked again, as an agent with work is.
func TestACoordinatorNeedNotAnswer(t *testing.T) {
	b := itsBench(t, "")
	b.say(Item{ID: "w1", Text: "A thread has started."})
	b.given()
	b.hear(ends("completed", 0))
	if last := b.d.lines[len(b.d.lines)-1]; b.a.s.More() || len(b.orders) > 0 || last.Kind != KindEnd || last.Outcome != Done {
		t.Errorf("the journal ends with %+v, and it is to %+v", last, b.orders)
	}
}

// What a coordinator is told of another computer says nothing of files, which it has not.
func TestACoordinatorHearsNothingOfFiles(t *testing.T) {
	b := itsBench(t, "")
	b.say(person("m1", "Plan the trip."))
	b.given()
	b.hear(says("m:1", "I look for somebody."))
	b.opt.Boot = "boot2"
	b.stay("B", "claude-code")
	b.opt.Room = 10
	b.opt.File = func(string) string { return "" }
	b.say(person("m2", "And hurry."))
	got := b.given()
	if !strings.Contains(got, "because its computer went away.") || !strings.Contains(got, "I look for somebody.") || !strings.Contains(got, "Plan the trip.") {
		t.Errorf("it is told %q", got)
	}
	for _, word := range []string{"file", "folder", "The goal"} {
		if strings.Contains(got, word) {
			t.Errorf("it is told of a %s: %q", word, got)
		}
	}
}
