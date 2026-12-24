//go:build integration

package threads_test

import (
	"testing"

	"example.com/app/project/threads"
	pb "example.com/app/shared/gen/protocolv1"
)

// script starts what a schedule does: a hidden thread whose goal is a command.
func (w *world) script(command string) string {
	w.t.Helper()
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Backup", Goal: command, Harness: "script", ScheduleRun: "sr_1", Hidden: true})
	if err != nil {
		w.t.Fatal(err)
	}
	return th.Id
}

// began is the last stay on a computer, once its program has said something. That was given all there is to do, also when
// the one before it was in the middle of something.
func (c *pc) began() *pb.RunAssigned {
	for c.hear() {
	}
	c.write(&pb.AgentLine{Body: []byte("turn")})
	c.say("Working on it.")
	c.post(100, true)
	all := c.l.assigned()
	return all[len(all)-1]
}

// over ends the last turn of a stay, and then the stay.
func (c *pc) over(how string) {
	c.end(how)
	c.leave("")
	c.post(100, true)
	c.post(100, true)
}

// A script is its command once more in each run, and nothing that anybody says to it. Its run is the whole thread, and
// the coordinator does not hear of it.
func TestAScriptHasItsCommandAndNothingElse(t *testing.T) {
	w := durableWorld(t)
	c, other := w.durably("m1"), w.durably("m2")
	other.away()
	th := w.script("make backup")
	same(t, "it starts", c.l.told(t), "run: make backup")
	if a := c.began(); a.Prompt != "" {
		t.Errorf("it is also told %q", a.Prompt)
	}
	was := len(c.l.events())
	w.message(th, "rm -rf /")
	if now, mail := len(c.l.events()), w.count(`SELECT count(*) FROM agent_mail`); now != was || mail > 0 {
		t.Errorf("a message to it is sent to it: %d events, %d items", now-was, mail)
	}

	c.away()
	other.back()
	w.side.MachineLost(w.ctx, "m1", "offline")
	same(t, "it starts again on another computer", other.l.told(t), "run: make backup")
	other.began()
	other.over("done")
	if got := w.thread(th); got.State != "done" || got.InTurn {
		t.Errorf("once it is over its thread is %s (in a turn: %v)", got.State, got.InTurn)
	}
	if n := w.count(`SELECT count(*) FROM wakes`); n > 0 {
		t.Errorf("the coordinator hears of it %d times", n)
	}
}

// A script that comes to nothing fails its thread, and is not tried again before somebody says so.
func TestAScriptThatComesToNothing(t *testing.T) {
	const none = "could not start script: there is no sh"
	for what, ends := range map[string]struct {
		how    func(w *world, c *pc, thread string)
		reason string
	}{
		"it has no shell": {func(_ *world, c *pc, _ string) {
			for c.hear() {
			}
			c.leave(none)
			c.post(100, true)
			c.post(100, true)
		}, none},
		"its exit code is another one": {func(_ *world, c *pc, _ string) { c.began(); c.over("failed") }, ""},
		"its schedule has it end": {func(_ *world, c *pc, _ string) {
			c.began()
			c.leave("")
			c.post(100, true)
			c.post(100, true)
		}, ""},
		"it was stopped": {func(w *world, c *pc, thread string) {
			c.began()
			w.act(thread, "stop")
			for c.hear() {
			}
			c.leave("")
			c.post(100, true)
			c.post(100, true)
		}, ""},
	} {
		w := durableWorld(t)
		c := w.durably("m1")
		th := w.script("make backup")
		ends.how(w, c, th)
		c.beat()
		w.side.Hub.ReplacePaused(w.ctx)
		w.side.Hub.PlaceStrays(w.ctx)
		if got := w.thread(th); got.State != "failed" || got.Reason != ends.reason || len(w.runs(th)) != 1 {
			t.Errorf("%s: after %d runs its thread is %s (%q)", what, len(w.runs(th)), got.State, got.Reason)
		}
		w.act(th, "retry")
		same(t, what+", and it is tried again", c.l.told(t), "run: make backup")
	}
}
