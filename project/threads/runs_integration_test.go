//go:build integration

package threads_test

import (
	"fmt"
	"testing"

	"example.com/app/project/side"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func (w *world) wakeKinds() []string {
	w.t.Helper()
	const project = "p1"
	rows, err := w.pool.Query(w.ctx, `SELECT kind FROM wakes WHERE project_id = $1 ORDER BY created_at, id`, project)
	if err != nil {
		w.t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			w.t.Fatal(err)
		}
		out = append(out, k)
	}
	return out
}

func TestOnlyTheRunsOwnComputerSpeaksForIt(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	other := w.pc("m2")
	calls := map[string]func(d *computers.Machine, run string) error{
		"RunAccepted": func(d *computers.Machine, run string) error {
			return w.side.Hub.RunAccepted(w.ctx, d, &pb.RunAccept{Run: run})
		},
		"RunLines": func(d *computers.Machine, run string) error {
			_, err := w.side.Hub.RunLines(w.ctx, d, &pb.RunLines{Run: run, After: uint64(len(c.log)), Lines: []*pb.AgentLine{{N: uint64(len(c.log)) + 1, Run: run}}})
			return err
		},
		"JournalGet": func(d *computers.Machine, run string) error {
			_, err := w.side.Hub.JournalGet(w.ctx, d, &pb.JournalGet{Run: run})
			return err
		},
		"RunFinished": func(d *computers.Machine, run string) error {
			return w.side.Hub.RunFinished(w.ctx, d, &pb.RunFinish{Run: run, State: "failed", Error: "intruder"})
		},
		"RunLease": func(d *computers.Machine, run string) error {
			_, err := w.side.Hub.RunLease(w.ctx, d, &pb.LeaseGet{Run: run})
			return err
		},
		"AgentTool": func(d *computers.Machine, run string) error {
			_, err := w.side.Hub.AgentTool(w.ctx, d, &pb.AgentToolCall{Run: run, Tool: "sessions_list"})
			return err
		},
	}
	for name, call := range calls {
		if err := call(other.d, c.run); err == nil || codeOf(t, err) != "forbidden" {
			t.Errorf("%s from another computer = %v, want forbidden", name, err)
		}
		if err := call(c.d, "r_missing"); err == nil || codeOf(t, err) != "not_found" {
			t.Errorf("%s for an unknown run = %v, want not_found", name, err)
		}
	}
	j, err := w.side.Journals.Read(w.ctx, th)
	if run := w.run(c.run); err != nil || run.State != "running" || j.N != uint64(len(c.log)) {
		t.Fatalf("the refused calls changed the run: %s, %d lines (%v)", run.State, j.N, err)
	}
	if th := w.thread(th); th.State != "working" {
		t.Fatalf("the refused calls changed the thread: %s", th.State)
	}
}

func TestTheCardSaysWhatTheAgentDoesNow(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	says := func(when, want string) {
		t.Helper()
		c.post(100, true)
		if got := w.thread(th).Latest; got != want {
			t.Errorf("%s: %q, want %q", when, got, want)
		}
	}
	c.say("Reading the login code\nthen more")
	says("a message is its first line", "Reading the login code")
	c.step()
	says("a step is its title", "Look around")
	more := &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: " more", Append: true}}}
	c.write(&pb.AgentLine{Body: []byte("said"), Event: more})
	says("the rest of an earlier message is nothing new", "Look around")
}

func TestAThreadThatWaitsForYouWorksOnceItsAgentBeginsATurn(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	w.side.Hub.Move(w.ctx, th, "needs_you", "", "")
	c.write(&pb.AgentLine{Body: []byte("said"), Event: &pb.StreamEvent{Body: &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{State: "running"}}}})
	c.post(100, true)
	if th := w.thread(th); th.State != "working" {
		t.Errorf("the thread is %s", th.State)
	}
}

// A run that ends because its connection was taken away has another one at once, with all that its agent did.
func TestARunReleasedWhenItStopsIsPlacedAgain(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	was := c.run
	w.side.Hub.ReleaseWhenStopped(was)
	c.leave("")
	c.post(100, true)
	c.post(100, true)
	next, as := w.activeRun(th), c.l.assigned()
	if next.ID == was || len(as) != 2 || as[1].Run.Id != next.ID || int(as[1].Agent.Lines) != len(c.log) {
		t.Errorf("after %s it has %s, and its computer was given %v", was, next.ID, as)
	}
}

// Bug: a run whose computer connected anew in the moment it took the run was "starting" from then on, and what you wrote
// to its thread was held for ever.
// Property: whenever in the one the other happens, a run that its computer took runs.
func TestARunThatRunsStaysSo(t *testing.T) {
	w := projectWorld(t)
	c := w.pc("m1")
	hook := w.inBetween(side.Config{})
	for _, comesFirst := range []bool{false, true} {
		for n, more := 1, true; more; n++ {
			th := w.start("Make a page")
			run := w.activeRun(th).ID
			first, second := func() {
				if err := w.side.Hub.RunAccepted(w.ctx, c.d, &pb.RunAccept{Run: run}); err != nil {
					t.Error(err)
				}
			}, func() { w.side.Hub.ResumeRunsOn(w.ctx, c.d) }
			if comesFirst {
				first, second = second, first
			}
			more = hook.Before(n, second, first)
			if r := w.run(run); more && r.State != "running" {
				t.Errorf("query %d, its computer comes first: %v: the run is %s", n, comesFirst, r.State)
			}
			w.act(th, "resolve")
		}
	}
}

// Bug: a coordinator never heard of a thread that was done when the project's side was stopped right after storing that.
// Property: whichever is the last thing that it stores while a computer tells it, there is one wake for the thread
// afterwards.
func TestTheCoordinatorHearsOnceOfAThreadThatIsDone(t *testing.T) {
	w, cfg := projectWorld(t), side.Config{}
	w.inBetween(cfg)
	computers := 0
	for how, does := range map[string]func(c *pc){
		"it is done": func(c *pc) {
			c.say("It is there.")
			c.end("done")
		},
		"it is done, and its program ends": func(c *pc) {
			c.say("It is there.")
			c.end("done")
			c.leave("")
		},
		"its program does not start": func(c *pc) { c.leave("the disk is full") },
	} {
		for n, more := 1, true; more; n++ {
			computers++
			c := w.pc(fmt.Sprint("m", computers))
			th := w.start("Make a page")
			for c.hear() {
			}
			does(c)
			w.hook.Writes = true
			more = w.stopped(cfg, n, func() { c.post(100, true) })
			c.away()
			w.calm(c)
			if heard := w.count(`SELECT count(*) FROM wakes WHERE envelope LIKE '%' || $1 || '%'`, th); heard != 1 {
				t.Errorf("%s, query %d: the coordinator hears of it %d times; the thread is %s", how, n, heard, w.thread(th).State)
			}
			c.away()
		}
	}
}
