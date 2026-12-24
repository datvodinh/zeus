//go:build integration

package threads_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"example.com/app/project/side"
	"example.com/app/project/threads"
	"example.com/app/shared/computers"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func say(id, text string) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text}}}
}

// working is a thread whose run its computer accepted: mid-turn on m1.
type working struct {
	w      *world
	thread string
	run    string
	d      *computers.Machine
	l      *link
	next   uint64
}

func startWorking(t *testing.T, w *world) *working {
	t.Helper()
	if _, err := w.q.GetProject(w.ctx, "p1"); err != nil {
		w.project()
	}
	d := w.online.Get("m1")
	var l *link
	if d == nil {
		d, l = w.computer("m1")
	} else {
		l = d.Conn.(*link)
	}
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Fix login", Goal: "Make login work"})
	if err != nil {
		t.Fatal(err)
	}
	run := w.activeRun(th.Id)
	if err := w.side.Hub.RunAccepted(w.ctx, d, &pb.RunAccept{Run: run.ID, NativeSession: "native-1"}); err != nil {
		t.Fatal(err)
	}
	return &working{w: w, thread: th.Id, run: run.ID, d: d, l: l, next: 1}
}

// send hands the hub the run's next batch of events, as its daemon would.
func (k *working) send(evs ...*pb.StreamEvent) uint64 {
	k.w.t.Helper()
	upto, err := k.w.side.Hub.RunEvents(k.w.ctx, k.d, &pb.RunEvents{Run: k.run, FirstDseq: k.next, Events: evs})
	if err != nil {
		k.w.t.Fatalf("run events: %v", err)
	}
	k.next += uint64(len(evs))
	return upto
}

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
	w := newWorld(t)
	k := startWorking(t, w)
	other, _ := w.computer("m2")
	calls := map[string]func(d *computers.Machine, run string) error{
		"RunAccepted": func(d *computers.Machine, run string) error {
			return w.side.Hub.RunAccepted(w.ctx, d, &pb.RunAccept{Run: run})
		},
		"RunEvents": func(d *computers.Machine, run string) error {
			_, err := w.side.Hub.RunEvents(w.ctx, d, &pb.RunEvents{Run: run, FirstDseq: 1, Events: []*pb.StreamEvent{say("a", "intruder")}})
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
		if err := call(other, k.run); err == nil || codeOf(t, err) != "forbidden" {
			t.Errorf("%s from another computer = %v, want forbidden", name, err)
		}
		if err := call(k.d, "r_missing"); err == nil || codeOf(t, err) != "not_found" {
			t.Errorf("%s for an unknown run = %v, want not_found", name, err)
		}
	}
	if run := w.run(k.run); run.State != "running" || run.LastDseq != 0 {
		t.Fatalf("the refused calls changed the run: %s, dseq %d", run.State, run.LastDseq)
	}
	if th := w.thread(k.thread); th.State != "working" {
		t.Fatalf("the refused calls changed the thread: %s", th.State)
	}
}

func TestRunEventsStoresEachEventOnceWhateverTheDaemonResends(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	stream := eventlog.ThreadStream(k.thread)
	stored := func() []string {
		var out []string
		for _, ev := range w.events(stream) {
			if m := ev.GetAgentMessage(); m != nil {
				out = append(out, ev.Id+"="+m.Text)
			}
		}
		return out
	}
	batch := func(first uint64, evs ...*pb.StreamEvent) uint64 {
		t.Helper()
		upto, err := w.side.Hub.RunEvents(w.ctx, k.d, &pb.RunEvents{Run: k.run, FirstDseq: first, Events: evs})
		if err != nil {
			t.Fatal(err)
		}
		return upto
	}

	if upto := batch(1, say("a", "one"), say("b", "two"), say("c", "three")); upto != 3 {
		t.Fatalf("first batch stored up to %d, want 3", upto)
	}
	want := []string{k.run + ":a=one", k.run + ":b=two", k.run + ":c=three"}
	if got := stored(); !slices.Equal(got, want) {
		t.Fatalf("stored %v, want %v", got, want)
	}
	if upto := batch(1, say("a", "one"), say("b", "two"), say("c", "three")); upto != 3 {
		t.Fatalf("the same batch again answered %d, want 3", upto)
	}
	if upto := batch(2, say("b", "two")); upto != 3 {
		t.Fatalf("an older batch answered %d, want 3", upto)
	}
	if got := stored(); !slices.Equal(got, want) {
		t.Fatalf("a resent batch was stored again: %v", got)
	}
	if upto := batch(3, say("c", "three"), say("d", "four"), say("e", "five")); upto != 5 {
		t.Fatalf("an overlapping batch stored up to %d, want 5", upto)
	}
	want = append(want, k.run+":d=four", k.run+":e=five")
	if got := stored(); !slices.Equal(got, want) {
		t.Fatalf("after the overlap stored %v, want %v", got, want)
	}
	if upto := batch(9, say("z", "after a gap")); upto != 5 {
		t.Fatalf("a batch after a gap answered %d, want 5 so the daemon resends", upto)
	}
	if upto := batch(6); upto != 5 {
		t.Fatalf("an empty batch answered %d, want 5", upto)
	}
	if got := stored(); !slices.Equal(got, want) {
		t.Fatalf("a gap or an empty batch stored something: %v", got)
	}
	if run := w.run(k.run); run.LastDseq != 5 {
		t.Fatalf("the run's dseq = %d, want 5", run.LastDseq)
	}
}

func TestRunEventsKeepTheCardsLatestLine(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	k.send(say("a", "Reading the login code\nthen more"))
	if got := w.thread(k.thread).Latest; got != "Reading the login code" {
		t.Fatalf("latest = %q, want the message's first line", got)
	}
	k.send(&pb.StreamEvent{Id: "t", Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Tool: &pb.ToolInfo{Title: "Edit login.go"}}}})
	if got := w.thread(k.thread).Latest; got != "Edit login.go" {
		t.Fatalf("latest = %q, want the tool's title", got)
	}
	k.send(&pb.StreamEvent{Id: "a", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: " more", Append: true}}})
	if got := w.thread(k.thread).Latest; got != "Edit login.go" {
		t.Fatalf("latest = %q, a delta of an earlier message replaced it", got)
	}
}

func TestABlockedSessionNeedsYouUntilItRunsAgain(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	state := func(s string) *pb.StreamEvent {
		return &pb.StreamEvent{Body: &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{State: s}}}
	}
	k.send(state("blocked"))
	if th := w.thread(k.thread); th.State != "needs_you" {
		t.Fatalf("thread = %s, want needs_you", th.State)
	}
	k.send(state("running"))
	if th := w.thread(k.thread); th.State != "working" {
		t.Fatalf("thread = %s, want working again", th.State)
	}
}

func TestRunFinishedMidTurnEndsTheTurnAndKeepsItsOutputs(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	k.send(say("a", "All done"))
	err := w.side.Hub.RunFinished(w.ctx, k.d, &pb.RunFinish{
		Run: k.run, State: "anything but failed", Summary: "the daemon's summary",
		Outputs: []*pb.Output{{Kind: "link", Name: "PR", Url: "https://example.com/pr/1"}, {Id: "mine", Kind: "file", Name: "report"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if run := w.run(k.run); run.State != "finished" {
		t.Fatalf("run = %s, want finished", run.State)
	}
	th := w.thread(k.thread)
	if th.State != "review_ready" || th.InTurn {
		t.Fatalf("thread = %s, in turn %v; want review_ready with its outputs", th.State, th.InTurn)
	}
	var ids []string
	for _, ev := range w.events(eventlog.ThreadStream(k.thread)) {
		if o := ev.GetOutputAdded(); o != nil {
			if ev.Id != "out:"+o.Output.Id || o.Output.Id == "" {
				t.Fatalf("output event %q carries output %q", ev.Id, o.Output.Id)
			}
			ids = append(ids, o.Output.Id)
		}
	}
	if len(ids) != 2 || ids[1] != "mine" || !strings.HasPrefix(ids[0], "out") {
		t.Fatalf("outputs = %v, want a new id and the daemon's own", ids)
	}
	if got := w.wakeKinds(); !slices.Contains(got, "thread.idle") {
		t.Fatalf("wakes = %v, want thread.idle", got)
	}
}

func TestARunReleasedWhenItStopsIsPlacedAgainFromItsSummary(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	w.side.Hub.ReleaseWhenStopped(k.run)
	k.l.clear()
	if err := w.side.Hub.RunFinished(w.ctx, k.d, &pb.RunFinish{Run: k.run, State: "finished", Summary: "wrote the test"}); err != nil {
		t.Fatal(err)
	}
	next := w.activeRun(k.thread)
	if next.ID == k.run {
		t.Fatal("the thread has no new run")
	}
	as := k.l.assigned()
	if len(as) != 1 || as[0].Prompt != "Continue where you stopped. The goal: Make login work\n\nWhere you were: wrote the test" {
		t.Fatalf("assigned %v", as)
	}
	if as[0].ResumeSession != "native-1" {
		t.Fatalf("resume session = %q, want the earlier run's on the same computer", as[0].ResumeSession)
	}
}

// Bug: a run whose computer connected anew in the moment it took the run was "starting" from then on, and what you wrote
// to its thread was held for ever.
// Property: whenever in the one the other happens, a run that its computer took runs.
func TestARunThatRunsStaysSo(t *testing.T) {
	for core := range 2 {
		w := durableWorld(t)
		c := w.durably("m1")
		hook := w.inBetween(side.Config{Core: 1})
		w.core(core)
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
					t.Errorf("core %d, query %d, its computer comes first: %v: the run is %s", core, n, comesFirst, r.State)
				}
				w.act(th, "resolve")
			}
		}
	}
}

// Bug: a coordinator never heard of a thread that was done when the project's side was stopped right after storing that.
// Property: whichever is the last thing that it stores while a computer tells it, there is one wake for the thread
// afterwards.
func TestTheCoordinatorHearsOnceOfAThreadThatIsDone(t *testing.T) {
	w, cfg := durableWorld(t), side.Config{Core: 1}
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
			c := w.durably(fmt.Sprint("m", computers))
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
