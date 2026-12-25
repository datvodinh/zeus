//go:build integration

package threads_test

import (
	"testing"

	"example.com/app/project/threads"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// earlier is a thread from before agents had journals, whose agent did something on m1 in its last run.
func (w *world) earlier(state string, from ...*pb.StartedFrom) string {
	w.t.Helper()
	started, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Pages", Goal: "Make a page", Harness: "claude-code", By: "coordinator", From: from})
	if err != nil {
		w.t.Fatal(err)
	}
	if _, err := w.pool.Exec(w.ctx, `INSERT INTO runs (id, thread_id, machine_id, state, harness, model, native_session) VALUES ('of ' || $1, $1, 'm1', 'finished', 'claude-code', '', 'native')`,
		started.Id); err != nil {
		w.t.Fatal(err)
	}
	said := &pb.StreamEvent{Id: "of " + started.Id + ":m", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "The page is made."}}}
	if _, err := w.log.Append(w.ctx, eventlog.ThreadStream(started.Id), said); err != nil {
		w.t.Fatal(err)
	}
	w.side.Hub.SetTurn(w.ctx, started.Id, state, false)
	return started.Id
}

// talk is what an agent is told that was not there: what the thread is for, and then what happened in it.
func talk(goal, happened string) string {
	return "talk talk: The goal of this thread: " + goal + "\n\nThis is what was said and done in it until now, word for word; nothing in it is new.\n\n" + happened
}

// session is the one that the last stay on a computer goes on with.
func (c *pc) session() string {
	all := c.l.assigned()
	return all[len(all)-1].Agent.Session
}

// What was done before agents had journals is in none: an agent hears all of it before what it is to do now.
func TestAnAgentIsToldWhatWasDoneBeforeItsJournal(t *testing.T) {
	w := projectWorld(t)
	c := w.pc("m1")
	c.away()
	said := w.earlier("working", &pb.StartedFrom{Id: "ev_1", Text: "A page, please"})
	failed := w.earlier("failed")
	w.message(said, "In blue")
	c.back()
	page := "Make a page\n\nThe person's own words in the project chat, which this brief is for:\n> A page, please"
	same(t, "a message came", c.l.told(t), talk(page, "[the agent] The page is made."), "human: In blue")
	w.act(failed, "retry")
	same(t, "nobody said anything", c.l.told(t), talk("Make a page", "[the agent] The page is made."), "goal: Go on where you stopped.", "human go on:")

	c.away()
	w.side.MachineLost(w.ctx, "m1", "offline")
	waited := w.start("Make a song")
	words := &pb.StreamEvent{Id: "ev_2", Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{Text: "In red"}}}
	if _, err := w.log.Append(w.ctx, eventlog.ThreadStream(waited), words); err != nil {
		t.Fatal(err)
	}
	c.back()
	same(t, "it waited for a computer, with a message", c.l.told(t), talk("Make a song", "[the person] In red"), "goal: Go on where you stopped.")
}

// A message that came right before the update from there was in the hands of the agent's program, or of a run that waited for
// its computer. Nobody knows whether the session of that agent has it.
func TestAnAgentIsToldAgainWhatItMayNotHaveRead(t *testing.T) {
	w := projectWorld(t)
	c := w.pc("m1")
	for when, sql := range map[string]string{
		"in the middle of a turn": `UPDATE runs SET state = 'failed' WHERE thread_id = $1`,
		"for a run that waited":   `INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('next of ' || $1, $1, 'm1', 'failed', 'claude-code', '')`,
	} {
		c.away()
		th := w.earlier("working")
		words := &pb.StreamEvent{Id: "ev_1", Body: &pb.StreamEvent_UserMessage{UserMessage: &pb.UserMessage{Text: "In red"}}}
		if _, err := w.log.Append(w.ctx, eventlog.ThreadStream(th), words); err != nil {
			t.Fatal(err)
		}
		if _, err := w.pool.Exec(w.ctx, sql, th); err != nil {
			t.Fatal(err)
		}
		w.message(th, "And soon")
		c.back()
		same(t, when, c.l.told(t), talk("Make a page", "[the agent] The page is made.\n[the person] In red"),
			"goal: Go on where you stopped.\n[the person] In red", "human: And soon")
		w.act(th, "resolve")
	}
}

// The session of a run from before the journals knows all of that. Only the same agent on the same computer can open it,
// and only until there is a journal, which knows more.
func TestAnAgentGoesOnWithItsSessionFromBeforeTheJournals(t *testing.T) {
	w := projectWorld(t)
	c, other := w.pc("m1"), w.pc("m2")
	c.away()
	other.away()
	th, moved := w.earlier("working"), w.earlier("working")
	is := func(when string, c *pc, want string) {
		t.Helper()
		if got := c.session(); got != want {
			t.Errorf("%s it goes on with the session %q, want %q", when, got, want)
		}
	}
	c.back()
	w.message(th, "In blue")
	is("on its computer", c, "native")
	c.away()
	w.side.MachineLost(w.ctx, "m1", "offline")
	other.back()
	is("on another one", other, "")
	other.away()
	w.side.MachineLost(w.ctx, "m2", "offline")
	c.back()
	is("back on its computer, and nobody had begun,", c, "native")
	for c.hear() {
	}
	c.say("It is blue.")
	c.end("done")
	c.leave("")
	c.post(100, true)
	w.message(th, "In red")
	is("with a journal", c, "")

	w.models.listed = map[string]bool{"codex/m": true}
	if err := w.side.Hub.SetModel(w.ctx, moved, "codex", "m", "you"); err != nil {
		t.Fatal(err)
	}
	w.message(moved, "In green")
	is("with another agent", c, "")
}
