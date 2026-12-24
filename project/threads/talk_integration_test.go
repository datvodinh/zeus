//go:build integration

package threads_test

import (
	"testing"

	"example.com/app/project/threads"
	pb "example.com/app/shared/gen/protocolv1"
)

// talk is what an agent is told that was not there: what the thread is for, and then what happened in it.
func talk(goal, happened string) string {
	return "talk talk: The goal of this thread: " + goal + "\n\nThis is what was said and done in it until now, word for word; nothing in it is new.\n\n" + happened
}

// A thread keeps going when it comes to a computer that has no journals yet, and back.
func TestAThreadGoesFromOneCoreToTheOtherAndBack(t *testing.T) {
	w := durableWorld(t)
	w.core(0)
	old, l := w.computer("m1")
	started, err := w.side.Hub.Start(w.ctx, threads.StartArgs{
		Project: "p1", Title: "Pages", Goal: "Make a page", Harness: "claude-code", By: "coordinator", From: []*pb.StartedFrom{{Id: "ev_1", Text: "A page, please"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	th := started.Id
	w.finish(old, th, "The page is made.")

	w.core(1)
	c := w.durably("m2")
	w.online.Remove(old)
	w.message(th, "In blue")
	made := talk("Make a page\n\nThe person's own words in the project chat, which this brief is for:\n> A page, please", "[the agent] The page is made.")
	same(t, "its runs so far had no journal", c.l.told(t), made, "goal: Earlier in this thread: The page is made.", "human: In blue")
	for c.hear() {
	}
	c.say("It is blue.")
	c.end("done")
	c.leave("")
	c.post(100, true)

	c.away()
	w.online.Add(old)
	w.message(th, "In red")
	all := l.assigned()
	if got, want := all[len(all)-1].Prompt, "Earlier in this thread: It is blue.\n\nNew message: In red"; all[len(all)-1].Agent != nil || got != want {
		t.Errorf("a computer without journals is given %v and told %q, want %q", all[len(all)-1].Agent, got, want)
	}
	w.finish(old, th, "It is red.")

	w.online.Remove(old)
	c.back()
	w.message(th, "In green")
	same(t, "its last run had no journal", c.l.told(t), "settle settle:",
		made+"\n[the person] In blue\n[the agent] It is blue.\n[the person] In red\n[the agent] It is red.",
		"past: Earlier in this thread: It is red.", "human: In green")
}

// An agent that had no journal goes on in its session, if that can be: the same agent on the same computer.
func TestTheFirstJournalGoesOnInTheLastSession(t *testing.T) {
	w := durableWorld(t)
	w.core(0)
	c, other := w.durably("m1"), w.durably("m2")
	other.away()
	th := w.start("Make a page")
	w.finish(c.d, th, "The page is made.")
	w.core(1)
	w.message(th, "In blue")
	given := func(c *pc) string {
		all := c.l.assigned()
		return all[len(all)-1].GetAgent().GetSession()
	}
	if got := given(c); got != "native" {
		t.Errorf("its computer is to go on with the session %q", got)
	}
	c.away()
	other.back()
	w.side.MachineLost(w.ctx, "m1", "offline")
	if got := given(other); got != "" {
		t.Errorf("another computer is to go on with the session %q", got)
	}
	same(t, "nobody has begun", other.l.told(t), talk("Make a page", "[the agent] The page is made."), "goal: Earlier in this thread: The page is made.", "human: In blue")
	other.away()
	c.back()
	w.side.MachineLost(w.ctx, "m2", "offline")
	if got := given(c); got != "native" {
		t.Errorf("back on its computer it is to go on with the session %q", got)
	}
	for c.hear() {
	}
	c.say("It is blue.")
	c.end("done")
	c.leave("")
	c.post(100, true)
	w.message(th, "In red")
	if got := given(c); got != "" {
		t.Errorf("with a journal it is to go on with the session %q", got)
	}
}

func TestAnotherAgentHasNoUseForTheLastSession(t *testing.T) {
	w := durableWorld(t)
	w.core(0)
	c := w.durably("m1")
	th := w.start("Make a page")
	w.finish(c.d, th, "The page is made.")
	w.core(1)
	if err := w.side.Hub.SetModel(w.ctx, th, "codex", "", "you"); err != nil {
		t.Fatal(err)
	}
	w.message(th, "In blue")
	all := c.l.assigned()
	if a := all[len(all)-1]; a.Run.Harness != "codex" || a.GetAgent().GetSession() != "" {
		t.Errorf("%s is to go on with the session %q of Claude Code", a.Run.Harness, a.GetAgent().GetSession())
	}
}

// A computer without journals gets the few words of old about the run before, and not the talk that nobody has heard yet.
func TestAComputerWithoutJournalsIsNotToldTheTalk(t *testing.T) {
	w := durableWorld(t)
	w.core(0)
	old, l := w.computer("m1")
	th := w.start("Make a page")
	w.finish(old, th, "The page is made.")

	w.core(1)
	c := w.durably("m2")
	w.online.Remove(old)
	w.message(th, "In blue")
	same(t, "its runs so far had no journal", c.l.told(t), talk("Make a page", "[the agent] The page is made."), "goal: Earlier in this thread: The page is made.", "human: In blue")
	c.away()
	w.online.Add(old)
	w.side.MachineLost(w.ctx, "m2", "offline")
	all := l.assigned()
	if got, want := all[len(all)-1].Prompt, "Earlier in this thread: The page is made.\n\nNew message: In blue"; len(all) != 2 || got != want {
		t.Errorf("in its %d. run the computer without journals is told %q, want %q", len(all), got, want)
	}
}
