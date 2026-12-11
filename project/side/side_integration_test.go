//go:build integration

package side_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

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

func TestEmitRefreshesTheRowForChatButNotForAPullRequestChange(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	ctx := context.Background()
	out := w.Side.Emit(ctx, eventlog.ThreadStream("t1"), &pb.StreamEvent{Body: &pb.StreamEvent_QuietLine{QuietLine: &pb.QuietLine{Text: "x"}}})
	if out.Seq != 1 || out.Stream != eventlog.ThreadStream("t1") {
		t.Errorf("a thread event came back as %v", out)
	}
	w.Side.Emit(ctx, eventlog.ChatStream("p1"), &pb.StreamEvent{Body: &pb.StreamEvent_PullRequestChanged{PullRequestChanged: &pb.PullRequestChanged{}}})
	if rows := w.Events(t, "projects"); len(rows) != 0 {
		t.Fatalf("the projects stream has %v after a thread event and a pull request change", kinds(rows))
	}
	w.Side.Emit(ctx, eventlog.ChatStream("p1"), &pb.StreamEvent{Body: &pb.StreamEvent_ChatMessage{ChatMessage: &pb.ChatMessage{Author: "coordinator", Text: "done"}}})
	if rows := w.Events(t, "projects"); len(rows) != 1 || rows[0].GetProjectChanged().GetProject().GetUnread() != 1 {
		t.Fatalf("after a chat message the projects stream has %v", rows)
	}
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

func TestAuditWritesARow(t *testing.T) {
	w := sidetest.New(t)
	w.Side.Audit(context.Background(), "u1", "thing.done", map[string]string{"id": "x"})
	if n := count(t, w, `SELECT count(*) FROM audit WHERE actor = 'u1' AND action = 'thing.done' AND detail->>'id' = 'x'`); n != 1 {
		t.Fatalf("%d audit rows, want 1", n)
	}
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
		"m_nope": "no such computer", "m_new": "no such computer", "m_cap": "db only answers commands", "m_none": "bare has none of the coordinator's agents",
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
	if assigned.GetThread().GetId() != th.Id || !strings.Contains(assigned.GetPrompt(), "Build it") {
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
	res, ok, err := w.Side.FromMachine(ctx, m, &pb.Request{Params: &pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: assign.Id, FirstDseq: 1, Events: []*pb.StreamEvent{
		{Id: "a1", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "On it"}}},
	}}}})
	if !ok || err != nil || res.GetRunEventsAck() == nil {
		t.Fatalf("run.events: %v, ok %v, %v", res, ok, err)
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

func TestSettingsAreReadFromTheWorkspaceRow(t *testing.T) {
	w := sidetest.New(t)
	ctx := context.Background()
	exec(t, w, `INSERT INTO settings (key, value) VALUES ('workspace', '{"timeZone":"Asia/Tokyo","agentMode":"ask_every","inbound":"ask","someNewField":1}')`)
	st := w.Side.Settings(ctx)
	if st.TimeZone != "Asia/Tokyo" || st.AgentMode != "ask_every" || st.Inbound != "ask" {
		t.Fatalf("settings = %v", st)
	}
}

func TestAComputerThatIsGoneIsNoLongerOnlineForAProject(t *testing.T) {
	w := sidetest.New(t)
	w.Project(t, "p1", "One")
	m, _ := w.Machine(t, "m1", "mac", "claude-code")
	exec(t, w, `UPDATE projects SET coordinator_machine = 'm1' WHERE id = 'p1'`)
	state := func() string {
		t.Helper()
		res, err := ask(t, w, &pb.Request{Params: &pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}})
		if err != nil {
			t.Fatal(err)
		}
		return res.GetProjects().GetProjects()[0].GetCoordinatorState()
	}
	if got := state(); got != "ready" {
		t.Fatalf("coordinator state = %q with its computer connected", got)
	}
	w.Online.Remove(m)
	w.Side.MachineGone(context.Background(), "m1")
	if got := state(); got != "away" {
		t.Fatalf("coordinator state = %q with its computer gone", got)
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
