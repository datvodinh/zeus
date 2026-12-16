//go:build integration

package threads_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"example.com/app/project/threads"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestStartPlacesTheThreadOnTheComputerThatFits(t *testing.T) {
	w := newWorld(t)
	w.project()
	_, l := w.computer("m1")

	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Fix login", Goal: "Make login work"})
	if err != nil {
		t.Fatal(err)
	}
	row := w.thread(th.Id)
	if row.State != "working" || !row.InTurn || row.Harness != "claude-code" || row.Provider != "anthropic" {
		t.Fatalf("thread = state %s, in turn %v, harness %s, provider %s", row.State, row.InTurn, row.Harness, row.Provider)
	}
	if th.Harness != "claude-code" || th.State != "working" {
		t.Fatalf("Start returned %v, not the thread as placed", th)
	}
	if n := threads.NeedsFromJSON(row.Needs); n.Kind != "code" {
		t.Fatalf("needs = %v, want code by default", n)
	}
	run := w.activeRun(th.Id)
	if run.State != "starting" || pgval.Text(run.MachineID) != "m1" || run.Harness != "claude-code" {
		t.Fatalf("run = %s on %s with %s, want starting on m1 with claude-code", run.State, pgval.Text(run.MachineID), run.Harness)
	}
	as := l.assigned()
	if len(as) != 1 {
		t.Fatalf("the computer was assigned %d runs, want 1", len(as))
	}
	if as[0].Run.Id != run.ID || as[0].Prompt != "Make login work" || as[0].Thread.Id != th.Id || as[0].ResumeSession != "" {
		t.Fatalf("assignment = %v", as[0])
	}
	kinds := w.kinds(eventlog.ThreadStream(th.Id))
	for _, want := range []string{"thread.started", "run.placed"} {
		if !slices.Contains(kinds, want) {
			t.Fatalf("thread stream has %v, missing %s", kinds, want)
		}
	}
	card := w.events(eventlog.ChatStream("p1"))
	if len(card) == 0 || card[0].Id != "card:"+th.Id {
		t.Fatalf("the project's chat got no card for the thread: %v", card)
	}
}

func TestStartTakesTheProjectsOnlyRepo(t *testing.T) {
	w := newWorld(t)
	w.project()
	if _, err := w.pool.Exec(w.ctx, `UPDATE projects SET repos = '{acme/web}' WHERE id = 'p1'`); err != nil {
		t.Fatal(err)
	}
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
	if err != nil {
		t.Fatal(err)
	}
	if th.Needs.Repo != "acme/web" {
		t.Fatalf("needs = %v, want the project's acme/web", th.Needs)
	}
	spelled, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G", Needs: &pb.Needs{Repo: "ACME/Web.git"}})
	if err != nil || spelled.Needs.Repo != "ACME/Web.git" {
		t.Fatalf("the project's repository spelled its own way: %v, %v", spelled, err)
	}
	// single-writer 2.5: a repository belongs to one project, so its threads name no other.
	if _, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G", Needs: &pb.Needs{Repo: "acme/api"}}); codeOf(t, err) != "bad_request" {
		t.Fatalf("a thread naming another repository: %v", err)
	}
}

func TestStartOfAHiddenThreadPostsNoCard(t *testing.T) {
	w := newWorld(t)
	w.project()
	w.computer("m1")
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Quiet", Goal: "Work", Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range w.events(eventlog.ChatStream("p1")) {
		if ev.GetThreadStarted() != nil {
			t.Fatalf("a hidden thread posted its card: %v", ev)
		}
	}
	if !slices.Contains(w.kinds(eventlog.ThreadStream(th.Id)), "thread.started") {
		t.Fatal("the thread's own stream has no start")
	}
}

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
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			w.project()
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
	w.side.Hub.Place(w.ctx, row, nil, "again")
	w.side.Hub.Place(w.ctx, row, []string{"m1"}, "elsewhere")
	if rs := w.runs(th.Id); len(rs) != 1 {
		t.Fatalf("the thread has %d runs, want 1", len(rs))
	}
	if n := len(l.assigned()); n > 1 {
		t.Fatalf("the computer was assigned %d runs", n)
	}
}

func TestTheStoreRefusesASecondActiveRunOfAThread(t *testing.T) {
	w := newWorld(t)
	w.project()
	w.computer("m1")
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = w.q.CreateRun(w.ctx, store.CreateRunParams{ID: "r_second", ThreadID: th.Id, MachineID: pgval.PText("m1"), State: "queued", Harness: "claude-code"})
	if err == nil || !strings.Contains(err.Error(), "runs_one_active") {
		t.Fatalf("a second active run was stored: %v", err)
	}
}

func TestPlaceKeepsAProjectOnTheComputersItIsLimitedTo(t *testing.T) {
	w := newWorld(t)
	w.project()
	w.computer("m1")
	w.computer("m2")
	if _, err := w.pool.Exec(w.ctx, `UPDATE projects SET machines = '{name-m2}' WHERE id = 'p1'`); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
		if err != nil {
			t.Fatal(err)
		}
		if got := pgval.Text(w.activeRun(th.Id).MachineID); got != "m2" {
			t.Fatalf("placed on %s, the project is limited to m2", got)
		}
	}
}

func TestPlaceLeavesOutAnAgentAtItsLimit(t *testing.T) {
	w := newWorld(t)
	w.project()
	w.machine("m1", computers.Facts{Harnesses: []string{"claude-code", "codex"}})
	w.connect("m1")
	if _, err := w.pool.Exec(w.ctx, `INSERT INTO usage_meters (login, provider, status, resets_at) VALUES ('claude-code:subscription', 'anthropic', 'limited', now() + interval '1 hour')`); err != nil {
		t.Fatal(err)
	}
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "T", Goal: "G"})
	if err != nil {
		t.Fatal(err)
	}
	if th.Harness != "codex" || th.Provider != "openai" {
		t.Fatalf("placed on %s (%s), want codex while Claude Code is at its limit", th.Harness, th.Provider)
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
