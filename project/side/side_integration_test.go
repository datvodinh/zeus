//go:build integration

package side_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/project/side"
	"example.com/app/project/side/sidetest"
	"example.com/app/project/threads"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

var ada = who.Identity{UserID: "u1", Name: "Ada"}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != code {
		t.Fatalf("error = %v, want a wire error %q", err, code)
	}
}

func count(t *testing.T, w *sidetest.World, sql string) int {
	t.Helper()
	var n int
	if err := w.Pool.QueryRow(context.Background(), sql).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

func exec(t *testing.T, w *sidetest.World, sql string, args ...any) {
	t.Helper()
	if _, err := w.Pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// ask sends one app request to the project side and fails unless it answers it.
func ask(t *testing.T, w *sidetest.World, req *pb.Request) (*pb.Response, error) {
	t.Helper()
	res, ok, err := w.Side.Request(context.Background(), ada, nil, req)
	if !ok {
		t.Fatalf("the project side did not take %T", req.Params)
	}
	return res, err
}

func kinds(evs []*pb.StreamEvent) []string {
	var out []string
	for _, ev := range evs {
		out = append(out, ev.Kind)
	}
	return out
}

func TestAChatMessageIsStoredWakesTheCoordinatorAndRefreshesTheProjectRow(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	res, err := ask(t, w, &pb.Request{Params: &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: "p1", Text: "ship it"}}})
	if err != nil || res.GetAccepted().GetId() == "" {
		t.Fatalf("chat.send = %v, %v", res, err)
	}
	chat := w.Events(t, eventlog.ChatStream("p1"))
	if len(chat) != 1 || chat[0].Id != res.GetAccepted().Id || chat[0].GetChatMessage().GetText() != "ship it" || chat[0].GetChatMessage().GetAuthor() != "human" {
		t.Fatalf("chat stream = %v", chat)
	}
	if n := count(t, w, `SELECT count(*) FROM wakes WHERE project_id = 'p1'`); n != 1 {
		t.Errorf("%d wakes queued, want 1", n)
	}
	rows := w.Events(t, "projects")
	if len(rows) == 0 || rows[len(rows)-1].GetProjectChanged().GetProject().GetLastMessage().GetText() != "ship it" {
		t.Errorf("the projects stream has %v, want the row with the new last message", rows)
	}
	_, err = ask(t, w, &pb.Request{Params: &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: "nope", Text: "hello"}}})
	wantCode(t, err, "not_found")
}

func TestOwnRunIsOnlyForTheComputerThatRunsIt(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	mine, _ := w.Machine(t, "m1", "mac", "claude-code")
	other, _ := w.Machine(t, "m2", "linux", "claude-code")
	exec(t, w, `INSERT INTO threads (id, project_id, title, goal, state) VALUES ('t1', 'p1', 'T', 'g', 'working')`)
	exec(t, w, `INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('r1', 't1', 'm1', 'running', 'claude-code', 'm')`)
	ctx := context.Background()
	if r, err := w.Side.OwnRun(ctx, mine, "r1"); err != nil || r.ID != "r1" {
		t.Errorf("its own run: %v, %v", r.ID, err)
	}
	_, err := w.Side.OwnRun(ctx, other, "r1")
	wantCode(t, err, "forbidden")
	_, err = w.Side.OwnRun(ctx, mine, "r_nope")
	wantCode(t, err, "not_found")

	_, ok, err := w.Side.FromMachine(ctx, other, &pb.Request{Params: &pb.Request_RunAccept{RunAccept: &pb.RunAccept{Run: "r1"}}})
	if !ok {
		t.Fatal("the project side did not take run.accept")
	}
	wantCode(t, err, "forbidden")
}

func TestProjectCreateWithoutAGitHubAppIsRefusedAndWritesNothing(t *testing.T) {
	w := sidetest.New(t)
	_, err := ask(t, w, &pb.Request{Params: &pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Web", Repository: "acme/web"}}})
	wantCode(t, err, "no_github_app")
	if n := count(t, w, `SELECT count(*) FROM projects`); n != 0 {
		t.Fatalf("%d projects were written", n)
	}
	_, err = ask(t, w, &pb.Request{Params: &pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Web"}}})
	wantCode(t, err, "repository_required")
}

func TestProjectRequestsChangeTheRowAndTheList(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	w.Project(t, "p2", "Two")
	yes := true
	res, err := ask(t, w, &pb.Request{Params: &pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: "p2", Pinned: &yes}}})
	if err != nil || !res.GetProject().GetProject().GetPinned() {
		t.Fatalf("project.flags = %v, %v", res, err)
	}
	res, err = ask(t, w, &pb.Request{Params: &pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: "p1", Name: "Renamed"}}})
	if err != nil || res.GetProject().GetProject().GetName() != "Renamed" {
		t.Fatalf("project.update = %v, %v", res, err)
	}
	res, err = ask(t, w, &pb.Request{Params: &pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range res.GetProjects().GetProjects() {
		names = append(names, p.Name)
	}
	if !slices.Equal(names, []string{"Two", "Renamed"}) {
		t.Errorf("project.list = %v, want the pinned project first", names)
	}
	if n := count(t, w, `SELECT count(*) FROM audit WHERE action IN ('project.flags', 'project.update')`); n != 2 {
		t.Errorf("%d audit rows, want 2", n)
	}
	_, err = ask(t, w, &pb.Request{Params: &pb.Request_ProjectRead{ProjectRead: &pb.ProjectRead{Project: "nope"}}})
	wantCode(t, err, "not_found")
}

func TestAProjectsCoordinatorComputerMustBeAbleToHostOne(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	w.Machine(t, "m_ok", "mac", "claude-code")
	w.Machine(t, "m_none", "bare", "codex")
	exec(t, w, `INSERT INTO machines (id, name, role, public_key, status, facts) VALUES ('m_cap', 'db', 'capability', 'k1', 'approved', '{"harnesses":["claude-code"]}')`)
	exec(t, w, `INSERT INTO machines (id, name, role, public_key, status, facts) VALUES ('m_new', 'new', 'agent', 'k2', 'pending', '{"harnesses":["claude-code"]}')`)
	update := func(machine string) error {
		_, err := ask(t, w, &pb.Request{Params: &pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: "p1", Name: "One", CoordinatorMachine: machine}}})
		return err
	}
	for machine, want := range map[string]string{
		"m_nope": "no such machine", "m_new": "no such machine", "m_cap": "db only answers commands", "m_none": "bare has none of the coordinator's agents",
	} {
		err := update(machine)
		wantCode(t, err, "bad_request")
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", machine, err, want)
		}
	}
	if p, _ := w.Q.GetProject(context.Background(), "p1"); p.CoordinatorMachine != "" {
		t.Fatalf("a refused computer was stored: %q", p.CoordinatorMachine)
	}
	if err := update("m_ok"); err != nil {
		t.Fatalf("a computer that can host: %v", err)
	}
	if p, _ := w.Q.GetProject(context.Background(), "p1"); p.CoordinatorMachine != "m_ok" {
		t.Errorf("coordinator computer = %q", p.CoordinatorMachine)
	}
	if got := w.Control.Changed(); !slices.Contains(got, "m_ok") {
		t.Errorf("the apps were told about %v, want the new host", got)
	}
}

func TestThreadRequestsStartListAndShowAThread(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	res, err := ask(t, w, &pb.Request{Params: &pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{Project: "p1", Goal: "Fix the login page. It is broken."}}})
	if err != nil {
		t.Fatal(err)
	}
	th := res.GetThreadDetail().GetThread()
	if th.GetTitle() != "Fix the login page" || th.GetProject() != "p1" || th.GetState() != "paused" {
		t.Fatalf("thread.spawn = %v, want a paused thread: no computer is paired", th)
	}
	res, err = ask(t, w, &pb.Request{Params: &pb.Request_ThreadList{ThreadList: &pb.ThreadList{Project: "p1"}}})
	if err != nil || len(res.GetThreads().GetThreads()) != 1 || res.GetThreads().GetThreads()[0].GetId() != th.Id {
		t.Fatalf("thread.list = %v, %v", res, err)
	}
	res, err = ask(t, w, &pb.Request{Params: &pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}})
	if err != nil || res.GetThreadDetail().GetThread().GetGoal() != "Fix the login page. It is broken." {
		t.Fatalf("thread.get = %v, %v", res, err)
	}
	_, err = ask(t, w, &pb.Request{Params: &pb.Request_ThreadSetInbound{ThreadSetInbound: &pb.ThreadSetInbound{Thread: th.Id, Inbound: "refuse"}}})
	if err != nil {
		t.Fatal(err)
	}
	if row, _ := w.Q.GetThread(context.Background(), th.Id); row.Inbound != "refuse" {
		t.Errorf("inbound = %q", row.Inbound)
	}
	_, err = ask(t, w, &pb.Request{Params: &pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: "th_nope"}}})
	wantCode(t, err, "not_found")
	if n := count(t, w, `SELECT count(*) FROM wakes WHERE kind = 'thread.spawned'`); n != 1 {
		t.Errorf("%d thread.spawned wakes, want 1", n)
	}
}

func TestAThreadStartsOnAConnectedComputerAndItsRunBelongsToIt(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	m, link := w.Machine(t, "m1", "mac", "claude-code")
	exec(t, w, `UPDATE machines SET role = 'code' WHERE id = 'm1'`)
	ctx := context.Background()
	th, err := w.Side.Hub.Start(ctx, threads.StartArgs{Project: "p1", Title: "Build", Goal: "Build it"})
	if err != nil {
		t.Fatal(err)
	}
	assigned := link.Next(t, func(ev *pb.Event) bool { return ev.GetRunAssigned() != nil }).GetRunAssigned()
	if items := assigned.GetAgent().GetItems(); assigned.GetThread().GetId() != th.Id || len(items) != 1 || items[0].Text != "Build it" {
		t.Fatalf("the computer was assigned %v", assigned)
	}
	assign := assigned.GetRun()
	_, ok, err := w.Side.FromMachine(ctx, m, &pb.Request{Params: &pb.Request_RunAccept{RunAccept: &pb.RunAccept{Run: assign.Id}}})
	if !ok || err != nil {
		t.Fatalf("run.accept: ok %v, %v", ok, err)
	}
	run, err := w.Q.GetRun(ctx, assign.Id)
	if err != nil || run.State != "running" || run.MachineID.String != "m1" {
		t.Fatalf("run = %+v, %v", run, err)
	}
	res, ok, err := w.Side.FromMachine(ctx, m, &pb.Request{Params: &pb.Request_RunLines{RunLines: &pb.RunLines{Run: assign.Id, Lines: []*pb.AgentLine{
		{N: 1, Run: assign.Id, Event: &pb.StreamEvent{Id: "a1", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "On it"}}}},
	}}}})
	if !ok || err != nil || res.GetRunLinesAck().GetUpto() != 1 {
		t.Fatalf("run.lines: %v, ok %v, %v", res, ok, err)
	}
	var said bool
	for _, ev := range w.Events(t, eventlog.ThreadStream(th.Id)) {
		said = said || ev.GetAgentMessage().GetText() == "On it"
	}
	if !said {
		t.Error("the agent's message is not on the thread's stream")
	}
}

func TestAgentAndScheduleRequestsGoToTheirFeatures(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	res, err := ask(t, w, &pb.Request{Params: &pb.Request_AgentSet{AgentSet: &pb.AgentSet{Agent: &pb.Agent{Harness: "codex"}}}})
	if err != nil || len(res.GetAgents().GetAgents()) != 1 {
		t.Fatalf("agent.set = %v, %v", res, err)
	}
	id := res.GetAgents().GetAgents()[0].GetId()
	_, err = ask(t, w, &pb.Request{Params: &pb.Request_AgentSet{AgentSet: &pb.AgentSet{Agent: &pb.Agent{Harness: "vim"}}}})
	wantCode(t, err, "bad_request")
	res, err = ask(t, w, &pb.Request{Params: &pb.Request_AgentDelete{AgentDelete: &pb.AgentDelete{Id: id}}})
	if err != nil || len(res.GetAgents().GetAgents()) != 0 {
		t.Fatalf("agent.delete = %v, %v", res, err)
	}

	res, err = ask(t, w, &pb.Request{Params: &pb.Request_ScheduleSet{ScheduleSet: &pb.ScheduleSet{Schedule: &pb.Schedule{
		Project: "p1", Name: "Report", Kind: "agent", Goal: "Write the weekly report", Cron: "0 9 * * 1",
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	sc := res.GetSchedule()
	if sc.GetCreatedBy() != "Ada" || sc.GetState() != "active" || sc.GetLabel() != "Mondays 09:00" || sc.GetTz() != "UTC" {
		t.Errorf("schedule = %v", sc)
	}
	if got := kinds(w.Events(t, eventlog.SchedulesStream("p1"))); !slices.Equal(got, []string{"schedule.created"}) {
		t.Errorf("the schedules stream has %v", got)
	}
	for _, req := range []*pb.Request{
		{Params: &pb.Request_ApprovalList{}},
		{Params: &pb.Request_QuestionList{}},
		{Params: &pb.Request_RuleList{}},
		{Params: &pb.Request_OutputList{OutputList: &pb.OutputList{Project: "p1"}}},
		{Params: &pb.Request_UsageList{}},
	} {
		if res, err := ask(t, w, req); err != nil || res == nil {
			t.Errorf("%T = %v, %v", req.Params, res, err)
		}
	}
}

func TestTickFiresADueScheduleAsAThread(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	res, err := ask(t, w, &pb.Request{Params: &pb.Request_ScheduleSet{ScheduleSet: &pb.ScheduleSet{Schedule: &pb.Schedule{
		Project: "p1", Name: "Sweep", Kind: "agent", Goal: "Sweep the backlog", Every: "1h",
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	exec(t, w, `UPDATE schedules SET next_run_at = now() - interval '2 seconds' WHERE id = $1`, res.GetSchedule().GetId())
	w.Side.Tick(context.Background())
	deadline := time.Now().Add(10 * time.Second)
	for count(t, w, `SELECT count(*) FROM threads WHERE project_id = 'p1' AND title = 'Sweep' AND goal = 'Sweep the backlog'`) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the due schedule started no thread within 10s")
		}
		time.Sleep(20 * time.Millisecond)
	}
	for count(t, w, `SELECT count(*) FROM schedule_runs WHERE thread_id IS NOT NULL`) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the schedule's run never pointed at its thread")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Bug: a computer that stays away was missed only in the moment this side was told of it, by whoever was here then.
func TestWhatRunsOnAComputerThatStaysAwayMoves(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	gone, _ := w.Worker(t, "gone", "gone")
	w.Worker(t, "back", "back")
	w.Worker(t, "other", "other")
	w.Online.Remove(gone)
	runs := func(thread, machine string) {
		exec(t, w, `INSERT INTO threads (id, project_id, title, goal, state, harness, in_turn) VALUES ($1, 'p1', 'T', 'g', 'working', 'claude-code', true)`, thread)
		if machine != "" {
			exec(t, w, `INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ('run ' || $1, $1, $2, 'running', 'claude-code', 'm')`, thread, machine)
		}
	}
	goesOn := func(thread string) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for count(t, w, `SELECT count(*) FROM runs WHERE thread_id = '`+thread+`' AND state IN ('queued', 'starting') AND machine_id <> 'gone'`) == 0 {
			if time.Now().After(deadline) {
				t.Fatalf("the thread %q is not on another computer", thread)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	runs("left behind", "gone")
	runs("is back", "back")
	w.Side.StayAway(t.Context(), []string{"gone", "back"})
	goesOn("left behind")
	if n := count(t, w, `SELECT count(*) FROM runs WHERE id = 'run is back' AND state = 'running'`); n != 1 {
		t.Error("a run was taken off a computer that is here again")
	}
	exec(t, w, `UPDATE threads SET state = 'done', in_turn = false`) // so that there is room for the next two
	exec(t, w, `UPDATE runs SET state = 'finished'`)
	runs("came later", "gone")
	runs("without a run", "")
	side.StraysNow(w.Side)
	w.Side.Tick(t.Context())
	goesOn("came later")
	goesOn("without a run")
}

// Bug: a thread that waited for a limit waited on when the project's side was stopped before that reset.
func TestAThreadGoesOnAfterALimitAlsoWhenTheProjectsSideIsStartedMeanwhile(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	w.Worker(t, "m1", "m1")
	exec(t, w, `INSERT INTO threads (id, project_id, title, goal, state, reason, harness) VALUES ('th', 'p1', 'T', 'g', 'paused', 'Waiting for the limit reset at 15:04', 'claude-code')`)
	exec(t, w, `INSERT INTO usage_meters (login, provider, status, resets_at) VALUES ('claude-code', 'anthropic', 'limited', now() + interval '1 second')`)
	w.Side.Start(t.Context())
	deadline := time.Now().Add(10 * time.Second)
	for count(t, w, `SELECT count(*) FROM runs WHERE thread_id = 'th'`) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the thread still waits")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Bug: a thread whose agent runs on a key waited for good once the key had cost its daily limit.
func TestAThreadGoesOnWhenTheDayOfItsKeyIsOver(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	w.Worker(t, "m1", "m1")
	exec(t, w, `UPDATE machines SET facts = facts || '{"signIns": [{"harness": "claude-code", "state": "yes", "kind": "api_key"}]}'`)
	exec(t, w, `INSERT INTO threads (id, project_id, title, goal, state, reason, harness) VALUES ('th', 'p1', 'T', 'g', 'paused', 'No agent login has room right now', 'claude-code')`)
	exec(t, w, `INSERT INTO usage_meters (login, provider, spend_day, spend_today_usd) VALUES ('claude-code:api_key', 'anthropic', now() AT TIME ZONE 'UTC' - interval '1 day', 20)`)
	side.StraysNow(w.Side)
	w.Side.Tick(t.Context())
	deadline := time.Now().Add(10 * time.Second)
	for count(t, w, `SELECT count(*) FROM runs WHERE thread_id = 'th'`) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the thread still waits")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestProjectDeleteTakesOnlyAnArchivedProjectAndSaysItWasRemoved(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	del := &pb.Request{Params: &pb.Request_ProjectDelete{ProjectDelete: &pb.ProjectDelete{Id: "p1"}}}
	_, err := ask(t, w, del)
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != "conflict" || we.Reason != "not_archived" {
		t.Fatalf("delete of a project that is not archived = %v, want conflict not_archived", err)
	}
	yes := true
	if _, err := ask(t, w, &pb.Request{Params: &pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: "p1", Archived: &yes}}}); err != nil {
		t.Fatal(err)
	}
	if res, err := ask(t, w, del); err != nil || res.GetDone() == nil {
		t.Fatalf("project.delete = %v, %v", res, err)
	}
	if n := count(t, w, `SELECT count(*) FROM projects WHERE id = 'p1'`); n != 0 {
		t.Fatalf("%d project rows left", n)
	}
	rows := w.Events(t, "projects")
	if last := rows[len(rows)-1]; last.Kind != "project.removed" || last.GetProjectRemoved().GetId() != "p1" {
		t.Fatalf("the projects stream ends with %v, want project.removed of p1", last)
	}
	_, err = ask(t, w, del)
	wantCode(t, err, "not_found")
}
