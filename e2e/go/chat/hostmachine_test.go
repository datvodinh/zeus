package chat

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func answered(t *testing.T, app *stack.App, project, text string) {
	t.Helper()
	app.Wait("chat:"+project, 30*time.Second, text, func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Author == "coordinator" && m.Text == text
	})
}

func hostOf(app *stack.App, project string) string {
	for _, p := range app.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}).GetProjects().GetProjects() {
		if p.Id == project {
			return p.CoordinatorMachine
		}
	}
	return ""
}

const sayHello = `{"rules":[{"match":["chat.message"],"steps":[{"text":"Hello from %s."}]}]}`

// The coordinator runs on your computer, never in the broker: the broker serves no coordinator socket, a new project
// runs its coordinator on the computer paired for it, and that computer takes no agent runs: with the worker off, a
// thread waits for a computer. A computer that is off is TestAProjectWhoseComputerIsOff (onhost).
func TestCoordinatorRunsOnYourComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	// Asked as the owner: without a session every path under /v1 answers 401, whether it exists or not.
	if code, _ := br.Get("/v1/coordinator"); code == http.StatusOK || code == http.StatusUnauthorized || code == http.StatusSwitchingProtocols {
		t.Fatalf("the broker still serves a coordinator socket: %d", code)
	}
	co := b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1))
	app.Subscribe("fleet")
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	pr := kit.NewProject(t, app, "First")
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hi"}})
	answered(t, app, pr.Id, "Hello from the coordinator computer.")
	if got, want := hostOf(app, pr.Id), machineID(t, app, stack.CoordinatorName); got != want {
		t.Fatalf("the project runs on %q, want the coordinator computer %q", got, want)
	}

	linux.Proc.Stop()
	app.Wait("fleet", 20*time.Second, "linux-1 offline", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return ev.Kind == "computer.offline" && c != nil && c.Machine.GetName() == "linux-1"
	})
	co.SetScenario(kit.CoordStart)
	th := kit.StartThread(t, app, pr.Id, "start: tidy up")
	kit.WaitState(t, app, pr.Id, th.Id, "paused")
	if runs := b.Strings(`SELECT r.id FROM `+co.RecordsSchema()+`.runs r WHERE r.machine_id = $1`, machineID(t, app, stack.CoordinatorName)); len(runs) != 0 {
		t.Fatalf("the coordinator computer got agent runs: %v", runs)
	}
}

// Only the computer that runs a turn speaks for it: another paired computer cannot call the coordinator's tools, end
// the turn, or report a sign-in for it.
func TestCoordinatorTurnBelongsToItsComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	co := b.StartCoordinator(`{"rules":[{"match":["chat.message"],"steps":[{"sleep_ms":6000},{"text":"Done thinking."}]}]}`)
	pr := kit.NewProject(t, app, "Mine")
	wakes := co.RecordsSchema() + ".wakes"
	other := b.Pair(app, stack.MachineOpts{Name: "other", Role: "code"})
	other.Proc.Stop()
	raw := other.Raw(b)

	forbidden := func(what string, p any) {
		t.Helper()
		var err error
		// The project's computer learns of the raw connection from the broker's mirror, a moment after it is made.
		stack.Eventually(t, 10*time.Second, "the project's computer sees the other computer", func() bool {
			_, err = raw.Try(p)
			return err == nil || !strings.Contains(err.Error(), "not connected")
		})
		if err == nil || !strings.Contains(err.Error(), "forbidden") {
			t.Fatalf("%s from another computer: %v", what, err)
		}
	}

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "think"}})
	var wake string
	stack.Eventually(t, 20*time.Second, "the turn running", func() bool {
		ids := b.Strings(`SELECT id FROM `+wakes+` WHERE project_id = $1 AND state = 'running'`, pr.Id)
		if len(ids) == 1 {
			wake = ids[0]
		}
		return len(ids) == 1
	})
	stay := b.Strings(`SELECT stay FROM `+co.RecordsSchema()+`.coordinator_agents WHERE project_id = $1`, pr.Id)[0]
	forbidden("a tool call", &pb.Request_AgentTool{AgentTool: &pb.AgentToolCall{Run: stay, Call: "c1", Line: 1, Tool: "post_message", ArgsJson: `{"text":"I am the coordinator."}`}})
	forbidden("the end of its stay", &pb.Request_RunFinish{RunFinish: &pb.RunFinish{Run: stay, State: "finished"}})
	forbidden("a sign-in report", &pb.Request_LoginReport{LoginReport: &pb.LoginReport{Harness: "opencode", Run: wake, Code: "ABCD-1234", Url: "https://example.com/device"}})
	forbidden("live output", &pb.Request_RunLines{RunLines: &pb.RunLines{Run: stay, Lines: []*pb.AgentLine{{N: 1, Run: stay, Event: &pb.StreamEvent{Id: "x1", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "Forged."}}}}}}})

	answered(t, app, pr.Id, "Done thinking.")
	for _, ev := range app.Events("chat:" + pr.Id) {
		if m := ev.GetChatMessage(); m != nil && (strings.Contains(m.Text, "I am the coordinator") || strings.Contains(m.Text, "Forged")) {
			t.Fatalf("another computer wrote in the chat: %q", m.Text)
		}
	}
	// The answer is in the chat a moment before the computer says its turn is over.
	stack.Eventually(t, 10*time.Second, "the turn is over", func() bool {
		st := b.Strings(`SELECT state FROM `+wakes+` WHERE id = $1`, wake)
		return len(st) == 1 && st[0] == "done"
	})
}
