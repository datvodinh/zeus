//go:build integration

package threads_test

import (
	"errors"
	"testing"

	"google.golang.org/protobuf/proto"

	"example.com/app/project/threads"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestStartInAProjectThatDoesNotExistIsRefusedByTheStore(t *testing.T) {
	w := newWorld(t)
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "nope", Title: "T", Goal: "G"})
	if err == nil {
		t.Fatalf("Start = %v, want an error", th)
	}
	if n := w.count(`SELECT count(*) FROM threads`); n != 0 {
		t.Fatalf("%d threads were stored", n)
	}
}

func TestStartWithNoComputerPausesTheThreadWithAReasonAndAFix(t *testing.T) {
	cases := []struct {
		name  string
		setup func(w *world)
	}{
		{"no computer at all", func(*world) {}},
		{"the only computer is away", func(w *world) { w.machine("m1", computers.Facts{Harnesses: []string{"claude-code"}}) }},
		{"the only computer has no agent", func(w *world) {
			w.machine("m1", computers.Facts{})
			w.connect("m1")
		}},
		{"the only computer is not approved", func(w *world) {
			w.machine("m1", computers.Facts{Harnesses: []string{"claude-code"}})
			if _, err := w.q.SetMachineStatus(w.ctx, store.SetMachineStatusParams{ID: "m1", Status: "pending"}); err != nil {
				w.t.Fatal(err)
			}
			w.connect("m1")
		}},
		{"the only computer has an older version", func(w *world) {
			w.machine("m1", computers.Facts{Harnesses: []string{"claude-code"}})
			w.connect("m1")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := projectWorld(t)
			c.setup(w)
			th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
			if err != nil {
				t.Fatal(err)
			}
			if th.State != "paused" || th.Reason == "" || th.Fix == "" || th.PauseReason != "no_computer" {
				t.Fatalf("thread = %s, reason %q, fix %q, pause reason %q", th.State, th.Reason, th.Fix, th.PauseReason)
			}
			if rs := w.runs(th.Id); len(rs) != 0 {
				t.Fatalf("a paused thread got %d runs", len(rs))
			}
		})
	}
}

func TestPlaceNeverGivesAThreadASecondActiveRun(t *testing.T) {
	w := newWorld(t)
	w.project()
	_, l := w.computer("m1")
	w.computer("m2")
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
	if err != nil {
		t.Fatal(err)
	}
	row := w.thread(th.Id)
	w.side.Hub.Place(w.ctx, row, nil)
	w.side.Hub.Place(w.ctx, row, []string{"m1"})
	if rs := w.runs(th.Id); len(rs) != 1 {
		t.Fatalf("the thread has %d runs, want 1", len(rs))
	}
	if n := len(l.assigned()); n > 1 {
		t.Fatalf("the computer was assigned %d runs", n)
	}
}

func TestPlaceStopsAtTheParallelCapOfAnAgent(t *testing.T) {
	w := newWorld(t)
	w.project()
	w.computer("m1")
	var last *pb.Thread
	// The default cap is 3 runs per sign-in.
	for range 4 {
		th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
		if err != nil {
			t.Fatal(err)
		}
		last = th
	}
	if last.State != "paused" {
		t.Fatalf("the fourth thread is %s, want paused at the cap", last.State)
	}
	if n := w.count(`SELECT count(*) FROM runs`); n != 3 {
		t.Fatalf("%d runs, want 3", n)
	}
}

func TestAssignmentToAComputerThatDropsItStaysQueued(t *testing.T) {
	w := newWorld(t)
	w.project()
	_, l := w.computer("m1")
	l.err = errors.New("socket closed")
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
	if err != nil {
		t.Fatal(err)
	}
	if run := w.activeRun(th.Id); run.State != "queued" {
		t.Fatalf("run = %s, want queued until its computer takes it", run.State)
	}
	l.err = nil
	d := w.online.Get("m1")
	w.side.Hub.ResumeRunsOn(w.ctx, d)
	if run := w.activeRun(th.Id); run.State != "starting" {
		t.Fatalf("run = %s after the computer came back, want starting", run.State)
	}
	if n := len(l.assigned()); n != 2 {
		t.Fatalf("assigned %d times, want the first try and the resend", n)
	}
}

// Bug: a thread that started at the moment its computer came online stayed paused, as neither knew of the other.
// Property: whenever in the start of a thread its computer comes, the thread has a run.
func TestAThreadRunsWheneverItsComputerComes(t *testing.T) {
	w := newWorld(t)
	w.project()
	w.machine("m1", computers.Facts{Harnesses: []string{"claude-code"}, AllAgents: true})
	hook := w.inBetween()
	for n, more := 1, true; more; n++ {
		var d *computers.Machine
		var th string
		more = hook.Before(n, func() { d, _ = w.connect("m1"); w.side.MachineOnline(w.ctx, d) }, func() { th = w.start("G") })
		if row := w.thread(th); more && len(w.runs(th)) != 1 {
			t.Errorf("the computer came before query %d, and the thread is %s (%s) with %d runs", n, row.State, row.Reason, len(w.runs(th)))
		}
		if more {
			w.online.Remove(d)
			w.act(th, "resolve")
		}
	}
}

// Bug: a thread that had something to do when the project's side was stopped, right before it had a run, stayed "working"
// with nobody at work.
func TestAThreadThatNobodyWorksOnIsPlaced(t *testing.T) {
	const over = "finished"
	const blue, open, waits, heard = `{"id":"i","text":"And blue"}`, "NULL, false", `'"yes"', false`, `'"yes"', true`
	for name, c := range map[string]struct {
		state  string
		inTurn bool
		run    string // the state of its last run, if it had one
		item   string // what waits for its agent
		call   string // of its last run: its answer, and whether the agent has heard it
		placed bool
	}{
		"in a turn":               {"working", true, over, "", "", true},
		"in a turn, it asked you": {"needs_you", true, over, "", "", true},
		"in a turn, and it runs":  {"working", true, "running", "", "", false},
		"it never ran":            {"working", true, "", "", "", true},
		"opened before it ran":    {"working", false, "", "", "", false},
		"between two turns":       {"working", false, over, "", "", false},
		"a message waits":         {"working", false, over, blue, "", true},
		"a stop waits":            {"working", false, over, `{"id":"i","do":"stop"}`, "", false},
		"an answer waits":         {"needs_you", false, over, "", waits, true},
		"it heard the answer":     {"needs_you", false, over, "", heard, false},
		"it asked you":            {"needs_you", false, over, "", open, false},
		"it is from elsewhere":    {"review_ready", false, "", "", "", false},
		"paused":                  {"paused", false, over, blue, "", false},
		"resolved":                {"done", false, over, blue, waits, false},
		"failed":                  {"failed", false, over, "", waits, false},
	} {
		w := projectWorld(t)
		w.pc("m1")
		exec := func(sql string, args ...any) {
			t.Helper()
			if _, err := w.pool.Exec(w.ctx, sql, args...); err != nil {
				t.Fatal(err)
			}
		}
		exec(`INSERT INTO threads (id, project_id, title, goal, state, in_turn, harness) VALUES ('th', 'p1', 'Pages', 'Make a page', $1, $2, 'claude-code')`, c.state, c.inTurn)
		if c.run != "" {
			exec(`INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('r', 'th', 'm1', $1, 'claude-code', '')`, c.run)
		}
		exec(`INSERT INTO agent_journals (agent, project_id) VALUES ('th', 'p1')`)
		if c.item != "" {
			exec(`INSERT INTO agent_mail (agent, n, id, item) VALUES ('th', 1, 'i', $1)`, []byte(c.item))
		}
		if c.call != "" {
			exec(`INSERT INTO agent_calls (agent, id, line, answer, got) VALUES ('th', 'c1', 1, ` + c.call + `)`)
		}
		was := len(w.runs("th"))
		w.side.Hub.PlaceStrays(w.ctx)
		if now := len(w.runs("th")); now > was != c.placed {
			t.Errorf("%s: it had %d runs and has %d", name, was, now)
		}
	}
}

// A daemon of before agents had journals runs none, nor does one that the broker has a newer release for. Its thread
// starts once that has updated itself.
func TestAThreadWaitsForAnOlderDaemonToUpdateItself(t *testing.T) {
	for name, facts := range map[string]computers.Facts{
		"before journals":    {Harnesses: []string{"claude-code"}},
		"behind the release": {Harnesses: []string{"claude-code"}, AllAgents: true, UpdateTo: "1.5.0"},
	} {
		t.Run(name, func(t *testing.T) { waitsForItsUpdate(t, facts) })
	}
}

func waitsForItsUpdate(t *testing.T, facts computers.Facts) {
	w := projectWorld(t)
	w.machine("m1", facts)
	d, _ := w.connect("m1")
	th := w.start("Make a page")
	if row := w.thread(th); row.State != "paused" || row.Reason != "Every machine that fits has an older version of the app" || row.Fix != "It starts when one has updated itself" {
		t.Errorf("the thread is %s (%s: %s)", row.State, row.Reason, row.Fix)
	}
	w.online.Remove(d)
	if _, err := w.pool.Exec(w.ctx, `UPDATE machines SET facts = facts || '{"allAgents":true,"updateTo":""}'`); err != nil {
		t.Fatal(err)
	}
	d, l := w.connect("m1")
	w.side.MachineOnline(w.ctx, d)
	same(t, "it has updated itself", l.told(t), "goal: Make a page")
}

// Bug: the project's side was stopped right after a thread had changed, and its page or its card showed the old state from
// then on.
func TestAThreadThatWasShownWrongIsShownAgain(t *testing.T) {
	w := newWorld(t)
	w.project()
	id := w.start("G") // paused, as there is no computer
	for name, wrong := range map[string]func(*pb.Thread){
		"its state":     func(th *pb.Thread) { th.State = "working" },
		"its reason":    func(th *pb.Thread) { th.Reason = "" },
		"in a turn":     func(th *pb.Thread) { th.Active = true },
		"its line":      func(th *pb.Thread) { th.Latest = "Red is" },
		"nothing wrong": nil,
	} {
		for stream, event := range map[string]string{eventlog.ThreadStream(id): "thread", eventlog.ChatStream("p1"): "card:" + id} {
			is := threads.PB(w.thread(id))
			shown := proto.CloneOf(is)
			if wrong != nil {
				wrong(shown)
			}
			w.side.Emit(w.ctx, stream, &pb.StreamEvent{Id: event, Body: &pb.StreamEvent_ThreadState{ThreadState: &pb.ThreadState{Thread: shown}}})
			was := len(w.events(stream))
			w.side.Hub.ShowThreads(w.ctx)
			evs := w.events(stream)
			if last := evs[len(evs)-1]; last.Id != event || !proto.Equal(last.GetThreadState().GetThread(), is) || len(evs) > was != (wrong != nil) {
				t.Errorf("%s, %s: %d events more, the last one %v", event, name, len(evs)-was, last)
			}
		}
	}
}

// Bug: the project's side was stopped right after a thread was done, and its question stayed in the Inbox.
func TestAThreadThatIsDoneAsksNothing(t *testing.T) {
	w := newWorld(t)
	w.project()
	for state, open := range map[string]int{"done": 0, "needs_you": 1} {
		for _, sql := range []string{
			`INSERT INTO threads (id, project_id, title, goal, state) VALUES ($1, 'p1', 'Pages', 'Make a page', $1)`,
			`INSERT INTO questions (id, project_id, thread_id, source, body) VALUES ('of ' || $1, 'p1', $1, 'agent', jsonb_build_object('id', 'of ' || $1))`,
		} {
			if _, err := w.pool.Exec(w.ctx, sql, state); err != nil {
				t.Fatal(err)
			}
		}
		w.side.Hub.ShowThreads(w.ctx)
		if n := w.count(`SELECT count(*) FROM questions WHERE thread_id = $1 AND state = 'open'`, state); n != open {
			t.Errorf("a thread that is %q has %d open questions, want %d", state, n, open)
		}
	}
}

// A computer that may have a thread no more is told so at once, and the next one begins with all that the agent did there.
func TestWhoMayHaveAThreadNoMoreBringsItsWork(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	next := w.pc("m2")
	if _, err := w.pool.Exec(w.ctx, `UPDATE projects SET machines = '{}', coordinator_machine = 'm2'`); err != nil {
		t.Fatal(err)
	}
	c.say("One more word.")
	w.side.Hub.EndAccess(w.ctx, "p1", []string{"m1"})
	for c.hear() {
	}
	if !c.left {
		t.Error("its computer does not know that it may not go on")
	}
	if n := len(next.l.assigned()); n != 0 {
		t.Fatalf("the next one was given it %d times, before all of it was there", n)
	}
	c.post(100, true)
	if as := next.l.assigned(); len(as) != 1 || as[0].Thread.Id != th || int(as[0].Agent.Lines) != len(c.log) {
		t.Errorf("the next one was given %v, of %d lines", as, len(c.log))
	}
}
