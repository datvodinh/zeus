package chat

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

func machineNamed(t *testing.T, app *stack.App, name string) *pb.Machine {
	t.Helper()
	for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if mc.Name == name {
			return mc
		}
	}
	t.Fatalf("no machine %s", name)
	return nil
}

func projectRow(t *testing.T, app *stack.App, id string) *pb.Project {
	t.Helper()
	for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		if p.Id == id {
			return p
		}
	}
	t.Fatalf("no project %s", id)
	return nil
}

// waitRow waits for the project's row on the projects stream to say what f wants.
func waitRow(t *testing.T, app *stack.App, id, what string, f func(*pb.Project) bool) {
	t.Helper()
	stack.Eventually(t, 20*time.Second, what, func() bool {
		for _, ev := range slices.Backward(app.Events("projects")) {
			if p := ev.GetProjectChanged().GetProject(); p != nil && p.Id == id {
				return f(p)
			}
		}
		return false
	})
}

const nodeCommands = `{"commands":[{"name":"ping","description":"Answers pong","run":["echo","pong"]}]}`

// You choose the computer a project's coordinator runs on (contract 20): New Project sends it, the project's row says
// which computer it is and whether it is there, the computer's row lists the projects it hosts, and you can move a
// project later. A capability node cannot host. A computer can stop taking threads and take them again.
func TestChooseTheCoordinatorsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("projects", "fleet", "inbox")
	co := b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	b.Pair(app, stack.MachineOpts{Name: "db-node", Role: "capability", Commands: nodeCommands})

	lm, cm, node := machineNamed(t, app, "linux-1"), machineNamed(t, app, stack.CoordinatorName), machineNamed(t, app, "db-node")
	if !lm.CanHost || lm.HostBlocker != "" || !cm.CanHost || node.CanHost || node.HostBlocker != "capability" {
		t.Fatalf("who can host: linux %v %q, coordinator %v, node %v %q", lm.CanHost, lm.HostBlocker, cm.CanHost, node.CanHost, node.HostBlocker)
	}

	for what, id := range map[string]string{"a capability node": node.Id, "a computer that does not exist": "m_nope"} {
		if _, err := app.Try(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Nope", CoordinatorMachine: id}}); err == nil || !strings.Contains(err.Error(), "bad_request") {
			t.Fatalf("a project on %s: %v", what, err)
		}
	}

	// The chosen computer wins over the one paired as a coordinator.
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Chosen", CoordinatorMachine: lm.Id}}).GetProject().GetProject()
	app.Subscribe("chat:" + pr.Id)
	if pr.CoordinatorMachine != lm.Id || pr.CoordinatorState != "ready" {
		t.Fatalf("new project: on %q, %q", pr.CoordinatorMachine, pr.CoordinatorState)
	}
	if got := machineNamed(t, app, "linux-1").HostedProjects; !slices.Equal(got, []string{pr.Id}) {
		t.Fatalf("linux-1 hosts %v", got)
	}
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hi"}})
	answered(t, app, pr.Id, "Hello from linux-1.")

	// A project made with none starts on the computer its coordinator would take: the one paired as a coordinator.
	free := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Repository: stack.NewRepository("project"), MakeRepository: true, Name: "Free"}}).GetProject().GetProject()
	if free.CoordinatorMachine != cm.Id || free.CoordinatorState != "ready" {
		t.Fatalf("a project with no computer chosen: %q %q", free.CoordinatorMachine, free.CoordinatorState)
	}
	app.Subscribe("chat:" + free.Id)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: free.Id, Text: "hi"}})
	answered(t, app, free.Id, "Hello from the coordinator computer.")
	waitRow(t, app, free.Id, "the row names the computer it took", func(p *pb.Project) bool {
		return p.CoordinatorMachine == cm.Id && p.CoordinatorState == "ready"
	})

	// Its computer goes offline: the row says away, and ready again when it is back.
	linux.Proc.Stop()
	waitRow(t, app, pr.Id, "away while linux-1 is off", func(p *pb.Project) bool { return p.CoordinatorState == "away" })
	if got := projectRow(t, app, pr.Id).CoordinatorState; got != "away" {
		t.Fatalf("listed state %q", got)
	}
	linux.Run()
	waitRow(t, app, pr.Id, "ready when linux-1 is back", func(p *pb.Project) bool { return p.CoordinatorState == "ready" })

	// Move the project: the next turn runs on the new computer, and the two computers' rows trade the project.
	upd := &pb.ProjectUpdate{Id: pr.Id, Name: pr.Name, Env: pr.Env, SessionVisibility: pr.SessionVisibility, CoordinatorMachine: cm.Id}
	if moved := app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: upd}).GetProject().GetProject(); moved.CoordinatorMachine != cm.Id || moved.CoordinatorState != "ready" {
		t.Fatalf("after the move: %q %q", moved.CoordinatorMachine, moved.CoordinatorState)
	}
	stack.Eventually(t, 20*time.Second, "the computers' rows trade the project", func() bool {
		return len(machineNamed(t, app, "linux-1").HostedProjects) == 0 && slices.Contains(machineNamed(t, app, stack.CoordinatorName).HostedProjects, pr.Id)
	})
	co.SetScenario(`{"rules":[{"match":["after the move"],"steps":[{"text":"Moved."}]},{"match":["New event"],"steps":[{"sleep_ms":1}]}]}`)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "after the move"}})
	answered(t, app, pr.Id, "Moved.")
	// An update that names no computer keeps it.
	upd.CoordinatorMachine = ""
	if kept := app.Do(&pb.Request_ProjectUpdate{ProjectUpdate: upd}).GetProject().GetProject(); kept.CoordinatorMachine != cm.Id {
		t.Fatalf("an update without a computer moved the project to %q", kept.CoordinatorMachine)
	}
	upd.CoordinatorMachine = node.Id
	if _, err := app.Try(&pb.Request_ProjectUpdate{ProjectUpdate: upd}); err == nil {
		t.Fatal("moved a project to a capability node")
	}

	// linux-1 stops taking threads: a thread waits for a computer. It takes them again: the thread runs there.
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: lm.Id, Decision: "update", Role: "coordinator"}})
	if got := machineNamed(t, app, "linux-1").Role; got != "coordinator" {
		t.Fatalf("role %q", got)
	}
	co.SetScenario(kit.CoordStart)
	linux.SetScenario(`{"rules":[{"match":["start: tidy"],"steps":[{"text":"Tidied."}]}]}`)
	th := kit.StartThread(t, app, pr.Id, "start: tidy")
	kit.WaitState(t, app, pr.Id, th.Id, "paused")
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: lm.Id, Decision: "update", Role: "code"}})
	kit.WaitFinished(t, app, th.Id, 1)
	if _, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: node.Id, Decision: "update", Role: "code"}}); err == nil {
		t.Fatal("a capability node changed its role")
	}
	if _, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: lm.Id, Decision: "update", Role: "capability"}}); err == nil {
		t.Fatal("a computer became a capability node")
	}
}
