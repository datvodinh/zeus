package onhost

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A project whose records are on its coordinator's computer delegates like any other: the coordinator
// starts a thread, the thread runs on another of your computers, and the app follows it, all through the broker,
// which stores none of it.
func TestAThreadOfAProjectOnItsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(coordBasic)
	m := b.Pair(app, stack.MachineOpts{Name: "build-box", Role: "code", Scenario: workerBasic})
	var host string
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == stack.CoordinatorName {
			host = mc.Id
		}
	}
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Site", CoordinatorMachine: host}}).GetProject().GetProject()
	chat := "chat:" + pr.Id
	app.Subscribe(chat)

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "Write hello into a file please"}})
	started := app.Wait(chat, 30*time.Second, "thread started", func(ev *pb.StreamEvent) bool { return ev.GetThreadStarted() != nil })
	th := started.GetThreadStarted().Thread
	ts := "thread:" + th.Id
	app.Subscribe(ts)
	fin := app.Wait(ts, 60*time.Second, "thread finished", func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() != nil })
	if fin.GetThreadFinished().Summary != "Wrote hello.txt with hi in it." {
		t.Fatalf("finished: %v", fin)
	}
	placed := app.Wait(ts, 5*time.Second, "run placed", func(ev *pb.StreamEvent) bool { return ev.GetRunPlaced() != nil })
	if placed.GetRunPlaced().Run.MachineName != "build-box" {
		t.Fatalf("placed on %q", placed.GetRunPlaced().Run.MachineName)
	}
	if got, err := os.ReadFile(filepath.Join(m.State, "work", th.Id, "hello.txt")); err != nil || strings.TrimSpace(string(got)) != "hi" {
		t.Fatalf("the file on the computer that ran the thread: %q, %v", got, err)
	}

	// The thread is the project's: in its list, with its detail, and not in the broker's database.
	list := app.Do(&pb.Request_ThreadList{ThreadList: &pb.ThreadList{Project: pr.Id}}).GetThreads().GetThreads()
	if len(list) != 1 || list[0].Id != th.Id {
		t.Fatalf("the project's threads: %v", list)
	}
	if d := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail(); d.GetThread().GetId() != th.Id {
		t.Fatalf("the thread's detail: %v", d)
	}
	if ours := b.Strings(`SELECT count(*)::text FROM public.events WHERE stream = $1`, ts)[0] + " " + b.Holds(); ours != "0 0" {
		t.Fatalf("events of the thread and rows of a project in the broker: %s", ours)
	}
}

// onHost makes a project whose records are on the coordinator's computer, and follows its chat.
func onHost(t *testing.T, app *stack.App, name string) *pb.Project {
	t.Helper()
	var host string
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == stack.CoordinatorName {
			host = mc.Id
		}
	}
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: name, CoordinatorMachine: host}}).GetProject().GetProject()
	app.Subscribe("chat:" + pr.Id)
	return pr
}

// A run that lasts longer than a few heartbeats keeps running: the broker tells each place only about its own
// runs, so the broker's own project side does not take the run for one that moved away.
func TestALongRunOfAProjectOnItsComputerKeepsRunning(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerLong})
	pr := onHost(t, app, "Steady")
	th := kit.StartThread(t, app, pr.Id, "start: steady")
	kit.WaitFinished(t, app, th.Id, 1)
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "All steps done." {
		t.Fatalf("texts %q", txt)
	}
	if runs := kit.RunsOf(t, app, th.Id); len(runs) != 1 {
		t.Fatalf("one run from start to end: %v", runs)
	}
}

// The computer a run is on dies: the computer that holds the project hears it from the broker and moves the run to
// another of your computers.
func TestARunOfAProjectOnItsComputerMovesWhenAMachineDies(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{MoveAfter: 2 * time.Second})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(kit.CoordStart)
	m1 := b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerLong})
	m2 := b.Pair(app, stack.MachineOpts{Name: "beta", Role: "code", Scenario: workerLong})
	pr := onHost(t, app, "Moves")
	th := kit.StartThread(t, app, pr.Id, "start: long")
	app.Wait("thread:"+th.Id, 20*time.Second, "first words", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
	first := kit.RunsOf(t, app, th.Id)[0]
	victim, other := m1, m2
	if first.MachineName == "beta" {
		victim, other = m2, m1
	}
	victim.Proc.Kill()
	mv := app.Wait("thread:"+th.Id, 30*time.Second, "run moved", func(ev *pb.StreamEvent) bool { return ev.GetRunMoved() != nil }).GetRunMoved()
	if mv.From.MachineName != victim.Name || mv.To.MachineName != other.Name || !strings.Contains(mv.Reason, "offline") {
		t.Fatalf("moved %v", mv)
	}
	kit.WaitFinished(t, app, th.Id, 1)
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Picked up where it stopped." {
		t.Fatalf("texts %q", txt)
	}
}

const workerUsage = `{"rules":[
 {"match":["start: there"],"steps":[{"usage":0.6},{"text":"Done there."}]},
 {"match":["start: here"],"steps":[{"usage":0.3},{"text":"Done here."}]},
 {"match":["start: claude"],"steps":[{"text":"Done at last."}]}
]}`

// Usage is one across your projects, wherever each is kept: a key that projects on two of your computers run on is one
// meter in the apps, with the fuller reading of its window and what both have cost. The daily limit is for both. What
// waits for it, also the next message to an agent that has worked, goes on once you raise it.
func TestUsageSpansProjectsOnTheirComputers(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "second", Role: "coordinator", Scenario: kit.CoordStart})
	b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerUsage, ExtraEnv: []string{"ANTHROPIC_API_KEY=sk-ant-e2e-two-homes-0001"}})
	there := onHost(t, app, "There")
	here := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Here", CoordinatorMachine: machine(t, app, "second").Id}}).GetProject().GetProject()
	app.Subscribe("chat:" + here.Id)
	if held := machine(t, app, "second").HostedProjects; !slices.Contains(held, here.Id) {
		t.Fatalf("the second computer holds the other project: %v", held)
	}
	runsOn := func(project, text, harness string) (thread string) {
		t.Helper()
		th := kit.StartThread(t, app, project, text)
		kit.WaitFinished(t, app, th.Id, 1)
		if on := kit.RunsOf(t, app, th.Id)[0].Harness; on != harness {
			t.Fatalf("%q ran on %s, want %s", text, on, harness)
		}
		return th.Id
	}
	has := func(us []*pb.Usage, usd float64) bool {
		return len(us) == 1 && us[0].GetLogin() == "claude-code:api_key" && math.Abs(us[0].SpendTodayUsd-usd) < 0.001 && math.Abs(us[0].Utilization-0.6) < 0.01
	}
	shows := func(usd float64) {
		t.Helper()
		app.Wait("fleet", 10*time.Second, fmt.Sprintf("the key has cost %v dollars", usd), func(ev *pb.StreamEvent) bool {
			return has([]*pb.Usage{ev.GetUsage().GetUsage()}, usd)
		})
	}
	runsOn(there.Id, "start: there", "claude-code")
	shows(0.01)
	kit.SaveSettings(app, func(st *pb.Settings) { st.DailySpendCapUsd = 0.02 })
	records := kit.SchemaOf(t, b, here.Id)
	stack.Eventually(t, 20*time.Second, "the second computer has heard of the limit, and of what the key has cost", func() bool {
		return b.Strings(`SELECT value->>'dailySpendCapUsd' FROM ` + records + `.settings WHERE key = 'workspace'`)[0] == "0.02"
	})
	worked := runsOn(here.Id, "start: here", "claude-code")
	shows(0.02)
	if us := app.Do(&pb.Request_UsageList{UsageList: &pb.UsageList{}}).GetUsages().GetUsages(); !has(us, 0.02) {
		t.Fatalf("the list of meters: %v", us)
	}
	runsOn(here.Id, "start: here once more", "codex")
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: worked, Text: "start: here again"}})
	if th := kit.WaitState(t, app, here.Id, worked, "paused"); th.Reason != "The API key has reached its daily limit" {
		t.Fatalf("the thread waits: %s", th.Reason)
	}
	th := kit.StartThread(t, app, here.Id, "start: claude and nobody else")
	kit.WaitState(t, app, here.Id, th.Id, "paused")
	kit.SaveSettings(app, func(st *pb.Settings) { st.DailySpendCapUsd = 5 })
	kit.WaitFinished(t, app, th.Id, 1)
	kit.WaitFinished(t, app, worked, 2)
	shows(0.04)
}
