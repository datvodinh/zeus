package agent

import (
	"strings"
	"testing"
)

// A thread had an agent before there were journals. Its session goes on and hears nothing twice, and an agent that was
// not there is told the talk, once.
func TestTheTalkFromBeforeTheJournal(t *testing.T) {
	const talk = "The goal: Build the shed.\n[the person] Build the shed.\n[the agent] The floor is done."
	first := func(t *testing.T, session string) *bench {
		t.Helper()
		b := newBench(t, "claude-code")
		b.d = &disk{}
		a, err := Begin(b.d, b, &b.opt, &Stay{ID: "st1", Computer: "A", Harness: "claude-code", Session: session}, b.past(nil),
			Item{ID: "t1", Do: Talk, Text: talk}, Item{ID: "w1", Text: "Earlier in this thread: the floor."}, person("m1", "Paint it."))
		b.must(err)
		b.a = a
		b.must(a.Online())
		return b
	}
	opens := func(b *bench, session string) string {
		b.t.Helper()
		o := b.next(Start)
		b.hear(Record{Did: o.ID}, Record{Session: session})
		return o.Session
	}
	const news = "Earlier in this thread: the floor.\n\nMessage from the person:\nPaint it."
	t.Run("its session", func(t *testing.T) {
		b := first(t, "old")
		if from := opens(b, "old"); from != "old" {
			t.Errorf("the program goes on with %q", from)
		}
		if got := b.given(); got != news {
			t.Errorf("it is told %q", got)
		}
		b.hear(says("m:1", "It is red."), over("exit status 1"))
		b.wait(minute)
		if from := opens(b, "old"); from != "old" {
			t.Errorf("the next program goes on with %q", from)
		}
		if got := b.given(); strings.Contains(got, "The floor is done.") || !strings.Contains(got, "It is red.") || !strings.HasSuffix(got, "You were working on this:\n\n"+news) {
			t.Errorf("the next program is told %q", got)
		}
	})
	t.Run("its session, and no word of it", func(t *testing.T) {
		b := first(t, "old")
		b.next(Start)
		b.stay("A", "claude-code")
		b.wait(minute)
		opens(b, "old")
		if got := b.given(); got != news {
			t.Errorf("after a program that was given nothing it is told %q", got)
		}
		b.hear(runs("t:1", "completed", `{"command":"mix red"}`, "red"), over("killed"))
		b.wait(minute)
		opens(b, "old")
		if got := b.given(); !strings.Contains(got, "Nobody has read what you said about what you were working on") {
			t.Errorf("in the middle of a turn it is told %q", got)
		}
		b.hear(runs("t:2", "completed", `{"command":"paint"}`, "done"), ends("completed", 5), state("idle"), over("killed"))
		b.stay("A", "claude-code")
		b.say(person("m2", "And the roof."))
		b.wait(minute)
		opens(b, "old")
		if got := b.given(); strings.Contains(got, "Nobody has read") {
			t.Errorf("after its turns it is told %q", got)
		}
		b.hear(says("m:3", "It is blue."), ends("completed", 5), state("idle"))
		b.wait(never)
		b.next(Kill)
		b.hear(over(""))
		b.stay("A", "claude-code")
		b.say(person("m3", "And the door."))
		b.next(Start)
		b.stay("A", "claude-code")
		b.wait(minute)
		opens(b, "old")
		if got := b.given(); strings.Contains(got, "Nobody has read") {
			t.Errorf("after a program that said nothing it is told %q", got)
		}
	})
	t.Run("without a session", func(t *testing.T) {
		b := first(t, "")
		opens(b, "new")
		if got := b.given(); got != talk+"\n\n"+news {
			t.Errorf("it is told %q", got)
		}
	})
	t.Run("its session is gone", func(t *testing.T) {
		b := first(t, "old")
		b.hear(Record{Did: b.next(Start).ID}, over("no such session"))
		b.wait(minute)
		if from := opens(b, "new"); from != "" {
			t.Errorf("the next program goes on with %q", from)
		}
		if got := b.given(); got != talk+"\n\n"+news {
			t.Errorf("it is told %q", got)
		}
	})
	t.Run("another one than it was opened with", func(t *testing.T) {
		b := first(t, "old")
		opens(b, "new")
		if got := b.given(); got != talk+"\n\n"+news {
			t.Errorf("it is told %q", got)
		}
	})
	t.Run("another agent", func(t *testing.T) {
		b := first(t, "old")
		opens(b, "old")
		b.given()
		b.hear(says("m:1", "It is red."))
		b.stay("A", "codex")
		b.wait(minute)
		took := func(from string) {
			t.Helper()
			if got := b.given(); strings.Count(got, talk) != 1 || strings.Count(got, "It is red.") != 1 || !strings.HasSuffix(got, "You were working on this:\n\n"+news) {
				t.Errorf("%s it is told %q", from, got)
			}
		}
		took("at first")
		b.hear(runs("t:1", "completed", `{"command":"paint"}`, "done"), over("killed"))
		b.wait(minute)
		took("in a session that may not have read it,")
		b.opt.Room = 10
		b.stay("B", "codex")
		b.wait(minute)
		if got := b.given(); strings.Count(got, "The floor is done.") != 2 || !strings.Contains(got, "## What was said and done before this journal\n") {
			t.Errorf("with little room it is told %q", got)
		}
	})
	t.Run("a thread that had a journal before", func(t *testing.T) {
		b := newBench(t, "claude-code")
		b.say(person("m0", "Draw the shed."))
		b.given()
		b.hear(says("m:1", "Here it is."), ends("completed", 5), state("idle"))
		b.stay("A", "codex")
		b.say(Item{ID: "s1", Do: Settle, From: Human}, Item{ID: "t1", Do: Talk, Text: talk}, Item{ID: "w1", Text: "Earlier in this thread: the floor."}, person("m1", "Paint it."))
		if got := b.given(); strings.Count(got, talk) != 1 || !strings.Contains(got, noteClose+"\n\n"+talk+"\n\nThis is new:\n\n"+news) || !strings.Contains(got, "Here it is.") {
			t.Errorf("it is told %q", got)
		}
	})
}
