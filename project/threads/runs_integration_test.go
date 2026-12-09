//go:build integration

package threads_test

import (
	"slices"
	"strings"
	"testing"

	"example.com/app/project/threads"
	"example.com/app/shared/computers"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func say(id, text string) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text}}}
}

func turnEnd(reason string) *pb.StreamEvent {
	return &pb.StreamEvent{Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: reason}}}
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

func TestRunAcceptedMarksTheRunRunningAndKeepsItsSession(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	run := w.run(k.run)
	if run.State != "running" || run.NativeSession != "native-1" || !run.StartedAt.Valid {
		t.Fatalf("run = %s, session %q, started %v", run.State, run.NativeSession, run.StartedAt.Valid)
	}
	var last *pb.RunPlaced
	for _, ev := range w.events(eventlog.ThreadStream(k.thread)) {
		if p := ev.GetRunPlaced(); p != nil {
			last = p
		}
	}
	if last == nil || last.Run.State != "running" || last.Run.MachineName != "name-m1" {
		t.Fatalf("the apps were last told %v, want the run running on name-m1", last)
	}
}

func TestRunAcceptedAfterAFailedRestoreSaysSoInTheThread(t *testing.T) {
	w := newWorld(t)
	w.project()
	d, _ := w.computer("m1")
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
	if err != nil {
		t.Fatal(err)
	}
	run := w.activeRun(th.Id)
	if err := w.side.Hub.RunAccepted(w.ctx, d, &pb.RunAccept{Run: run.ID, RestoreError: "tar: short read"}); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ev := range w.events(eventlog.ThreadStream(th.Id)) {
		if q := ev.GetQuietLine(); q != nil && strings.Contains(q.Text, "could not be restored") {
			found = true
		}
	}
	if !found {
		t.Fatal("the thread does not say the work could not be restored")
	}
	if n := w.count(`SELECT count(*) FROM audit WHERE action = 'checkpoint.restore_failed' AND actor = 'm1' AND detail->>'error' = 'tar: short read'`); n != 1 {
		t.Fatalf("%d audit rows for the failed restore, want 1", n)
	}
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

func TestRunEventsGiveAnEventWithoutAnIDOne(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	k.send(say("", "no id"))
	for _, ev := range w.events(eventlog.ThreadStream(k.thread)) {
		if ev.GetAgentMessage() != nil {
			if !strings.HasPrefix(ev.Id, k.run+":ev") {
				t.Fatalf("id = %q, want one of the run's own", ev.Id)
			}
			return
		}
	}
	t.Fatal("the event was not stored")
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

func TestRunEventsKeepThePlanCounts(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	plan := func(states ...string) *pb.StreamEvent {
		p := &pb.PlanUpdate{}
		for i, s := range states {
			p.Steps = append(p.Steps, &pb.ChecklistStep{State: s, Text: "step " + string(rune('1'+i))})
		}
		return &pb.StreamEvent{Id: "plan", Body: &pb.StreamEvent_Plan{Plan: p}}
	}
	k.send(plan("done", "now", "todo"))
	th := w.thread(k.thread)
	if th.PlanNow != 2 || th.PlanTotal != 3 || th.PlanStep != "step 2" || th.Latest != "step 2" {
		t.Fatalf("plan = %d of %d %q, latest %q", th.PlanNow, th.PlanTotal, th.PlanStep, th.Latest)
	}
	k.send(plan("done", "done", "done"))
	th = w.thread(k.thread)
	if th.PlanNow != 3 || th.PlanTotal != 3 || th.PlanStep != "step 3" {
		t.Fatalf("plan = %d of %d %q, want 3 of 3", th.PlanNow, th.PlanTotal, th.PlanStep)
	}
	if got := w.side.Checkpoints.ChecklistText(w.ctx, k.thread); got != "- [done] step 1\n- [done] step 2\n- [done] step 3" {
		t.Fatalf("checklist = %q", got)
	}
}

func TestATurnThatEndsLeavesTheThreadBetweenTurnsAndWakesTheCoordinator(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	k.send(say("a", "Looking"), say("b", "  Login works now.  "), turnEnd("completed"))

	th := w.thread(k.thread)
	if th.State != "working" || th.InTurn {
		t.Fatalf("thread = %s, in turn %v; want working between turns", th.State, th.InTurn)
	}
	run := w.run(k.run)
	if run.State != "running" || run.Summary != "Login works now." {
		t.Fatalf("run = %s, summary %q; the process stays open and keeps its last message", run.State, run.Summary)
	}
	if got := w.wakeKinds(); !slices.Contains(got, "thread.idle") {
		t.Fatalf("wakes = %v, want thread.idle", got)
	}
	if n := w.count(`SELECT count(*) FROM wakes WHERE kind = 'thread.idle' AND envelope::jsonb->>'text' = 'Login works now.' AND envelope::jsonb->>'id' = $1`, k.thread); n != 1 {
		t.Fatalf("%d wakes carry the summary, want 1", n)
	}
	var fin *pb.StreamEvent
	for _, ev := range w.events(eventlog.ThreadStream(k.thread)) {
		if ev.GetThreadFinished() != nil {
			fin = ev
		}
	}
	if fin == nil || fin.Kind != "thread.idle" || fin.GetThreadFinished().Summary != "Login works now." {
		t.Fatalf("finished event = %v", fin)
	}
}

func TestATurnThatEndsWithAMessageQueuedBehindItKeepsTheThreadWorking(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	if _, err := w.side.Hub.Message(w.ctx, threads.Message{Thread: k.thread, Text: "also fix signup", Trust: "human"}); err != nil {
		t.Fatal(err)
	}
	k.send(say("a", "Login done"), turnEnd("completed"))
	if th := w.thread(k.thread); !th.InTurn || th.State != "working" {
		t.Fatalf("thread = %s, in turn %v; the queued message is its next turn", th.State, th.InTurn)
	}
	if got := w.wakeKinds(); slices.Contains(got, "thread.idle") {
		t.Fatalf("the coordinator was told the thread is idle with a message still queued: %v", got)
	}
	k.send(say("b", "Signup done"), turnEnd("completed"))
	if th := w.thread(k.thread); th.InTurn {
		t.Fatal("the thread is still in a turn after its last one ended")
	}
	if got := w.run(k.run).Summary; got != "Signup done" {
		t.Fatalf("summary = %q", got)
	}
}

func TestATurnThatEndsInAnErrorFailsTheThread(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	k.send(say("a", "It broke"), turnEnd("error"))
	if th := w.thread(k.thread); th.State != "failed" || th.InTurn {
		t.Fatalf("thread = %s, in turn %v; want failed", th.State, th.InTurn)
	}
	if got := w.wakeKinds(); !slices.Contains(got, "thread.failed") {
		t.Fatalf("wakes = %v, want thread.failed", got)
	}
}

func TestATurnThatLeftAnOutputEndsReviewReady(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	k.send(&pb.StreamEvent{Id: "o", Body: &pb.StreamEvent_OutputAdded{OutputAdded: &pb.OutputAdded{Output: &pb.Output{Id: "o1", Kind: "link", Name: "PR", Url: "https://example.com/pr/1"}}}},
		turnEnd("completed"))
	if th := w.thread(k.thread); th.State != "review_ready" || th.InTurn {
		t.Fatalf("thread = %s, in turn %v; want review_ready", th.State, th.InTurn)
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

func TestATurnCutShortByTheLimitPausesTheThreadUntilTheReset(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	k.l.clear()
	k.send(say("a", "Half way"), turnEnd("limited"))
	th := w.thread(k.thread)
	if th.State != "paused" || !strings.HasPrefix(th.Reason, "Waiting for the limit reset at ") || th.Fix == "" {
		t.Fatalf("thread = %s, reason %q, fix %q", th.State, th.Reason, th.Fix)
	}
	if run := w.run(k.run); run.State != "finished" || run.Summary != "Half way" {
		t.Fatalf("run = %s, summary %q", run.State, run.Summary)
	}
	if cs := k.l.cancels(); len(cs) != 1 || cs[0].Run != k.run || cs[0].Reason != "limit" {
		t.Fatalf("cancels = %v", cs)
	}
	if got := w.wakeKinds(); slices.Contains(got, "thread.idle") {
		t.Fatalf("a limited turn woke the coordinator as if it had ended: %v", got)
	}
}

func TestRunFinishedFailedFailsAWorkingThreadWithTheError(t *testing.T) {
	w := newWorld(t)
	k := startWorking(t, w)
	if err := w.side.Hub.RunFinished(w.ctx, k.d, &pb.RunFinish{Run: k.run, State: "failed", Error: "the CLI crashed", Summary: "got half way", NativeSession: "native-2"}); err != nil {
		t.Fatal(err)
	}
	run := w.run(k.run)
	if run.State != "failed" || run.Summary != "got half way" || run.NativeSession != "native-2" || !run.EndedAt.Valid {
		t.Fatalf("run = %s, summary %q, session %q, ended %v", run.State, run.Summary, run.NativeSession, run.EndedAt.Valid)
	}
	th := w.thread(k.thread)
	if th.State != "failed" || th.Reason != "the CLI crashed" || th.InTurn {
		t.Fatalf("thread = %s, reason %q, in turn %v", th.State, th.Reason, th.InTurn)
	}
	if n := w.count(`SELECT count(*) FROM wakes WHERE kind = 'thread.failed' AND envelope::jsonb->>'text' = 'the CLI crashed'`); n != 1 {
		t.Fatalf("%d thread.failed wakes, want 1", n)
	}
	before := len(w.events(eventlog.ThreadStream(k.thread)))
	if err := w.side.Hub.RunFinished(w.ctx, k.d, &pb.RunFinish{Run: k.run, State: "finished"}); err != nil {
		t.Fatal(err)
	}
	if w.run(k.run).State != "failed" || len(w.events(eventlog.ThreadStream(k.thread))) != before {
		t.Fatal("a second finish changed a run that had ended")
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

func TestSetRunStateRefusesARunThatDoesNotExist(t *testing.T) {
	w := newWorld(t)
	if _, err := w.side.Hub.SetRunState(w.ctx, "r_missing", "running"); err == nil {
		t.Fatal("SetRunState on a missing run succeeded")
	}
}
