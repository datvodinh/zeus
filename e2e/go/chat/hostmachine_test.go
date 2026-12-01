package chat

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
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

// The coordinator runs on one of your own computers (ADR 0007): a project takes a computer as soon as one can host it and
// keeps it. A computer paired as a coordinator is taken before the others and gets no agent runs. While a project's
// computer is off its messages wait, even with another computer free, and are answered when it is back. A project
// whose computer was removed takes another. There is no coordinator socket on the broker.
//
// This is a project the broker holds (-records-on-host=false). One whose records are on its computer refuses a
// message while that computer is off (onhost.TestAProjectWhoseComputerIsOff) and cannot take another computer by
// itself, because its records are on the first.
func TestCoordinatorRunsOnYourComputer(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host=false"}})
	_, app := b.Owner()
	first := kit.NewProject(t, app, "First")
	send := func(project, text string) {
		app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: project, Text: text}})
	}

	res, err := http.Get(b.URL + "/v1/coordinator")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode == http.StatusOK || res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusSwitchingProtocols {
		t.Fatalf("the broker still serves a coordinator socket: %d", res.StatusCode)
	}

	// No computer yet: the message waits.
	send(first.Id, "anyone there")
	time.Sleep(3 * time.Second)
	if got := b.Strings(`SELECT state FROM wakes WHERE project_id = $1`, first.Id); len(got) != 1 || got[0] != "queued" {
		t.Fatalf("with no computer the wake should wait: %v", got)
	}

	// The first computer that connects takes the project, though it is a worker.
	linux := b.Pair(app, stack.MachineOpts{Name: "linux-1", Role: "code", Scenario: strings.Replace(sayHello, "%s", "linux-1", 1)})
	answered(t, app, first.Id, "Hello from linux-1.")
	if got, want := hostOf(app, first.Id), machineID(t, app, "linux-1"); got != want {
		t.Fatalf("first project runs on %q, want linux-1 %q", got, want)
	}

	// A computer paired as a coordinator is taken first by a new project; the first project keeps its own.
	co := b.StartCoordinator(strings.Replace(sayHello, "%s", "the coordinator computer", 1) + "")
	second := kit.NewProject(t, app, "Second")
	send(second.Id, "hi")
	answered(t, app, second.Id, "Hello from the coordinator computer.")
	if got, want := hostOf(app, second.Id), machineID(t, app, stack.CoordinatorName); got != want {
		t.Fatalf("second project runs on %q, want the coordinator computer %q", got, want)
	}
	send(first.Id, "still you")
	stack.Eventually(t, 30*time.Second, "the first project's second answer from linux-1", func() bool {
		return strings.Count(linux.Calls(), "still you") > 0
	})
	if strings.Contains(co.Calls(), "still you") {
		t.Fatal("the first project's turn ran on another computer")
	}

	// The coordinator computer takes no agent runs: with the worker off, a thread waits for a computer.
	linux.Proc.Stop()
	app.Wait("fleet", 20*time.Second, "linux-1 offline", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return ev.Kind == "computer.offline" && c != nil && c.Machine.GetName() == "linux-1"
	})
	co.SetScenario(kit.CoordStart)
	th := kit.StartThread(t, app, second.Id, "start: tidy up")
	kit.WaitState(t, app, second.Id, th.Id, "paused")
	if runs := b.Strings(`SELECT r.id FROM runs r WHERE r.machine_id = $1`, machineID(t, app, stack.CoordinatorName)); len(runs) != 0 {
		t.Fatalf("the coordinator computer got agent runs: %v", runs)
	}

	// The first project's computer is off: its message waits though the coordinator computer is free.
	send(first.Id, "are you back")
	time.Sleep(4 * time.Second)
	if got := b.Strings(`SELECT state FROM wakes WHERE project_id = $1 AND state <> 'done'`, first.Id); len(got) != 1 || got[0] != "queued" {
		t.Fatalf("the wake should wait for linux-1: %v", got)
	}
	if strings.Contains(co.Calls(), "are you back") {
		t.Fatal("another computer answered for a project that has its own")
	}
	linux.SetScenario(`{"rules":[{"match":["are you back"],"steps":[{"text":"Back."}]},{"match":["New event"],"steps":[{"sleep_ms":1}]}]}`)
	linux.Run()
	answered(t, app, first.Id, "Back.")

	// Remove the first project's computer: the project takes another at its next turn.
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machineID(t, app, "linux-1"), Decision: "revoke"}})
	co.SetScenario(`{"rules":[{"match":["new home"],"steps":[{"text":"Moved in."}]},{"match":["New event"],"steps":[{"sleep_ms":1}]}]}`)
	send(first.Id, "new home")
	answered(t, app, first.Id, "Moved in.")
	if got, want := hostOf(app, first.Id), machineID(t, app, stack.CoordinatorName); got != want {
		t.Fatalf("after its computer was removed the first project runs on %q, want %q", got, want)
	}
}

// Only the computer that runs a turn speaks for it: another paired computer cannot call the coordinator's tools, end
// the turn, or lease the host's model login, and a computer with no turn running gets no host login either.
func TestCoordinatorTurnBelongsToItsComputer(t *testing.T) {
	// The broker holds the project, so the test can read the turn's row where the broker keeps it.
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host=false"}})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Mine")
	b.StartCoordinator(`{"rules":[{"match":["chat.message"],"steps":[{"sleep_ms":6000},{"text":"Done thinking."}]}]}`)
	other := b.Pair(app, stack.MachineOpts{Name: "other", Role: "code"})
	other.Proc.Stop()
	raw := other.Raw(b)

	forbidden := func(what string, p any) {
		t.Helper()
		if _, err := raw.Try(p); err == nil || !strings.Contains(err.Error(), "forbidden") {
			t.Fatalf("%s from another computer: %v", what, err)
		}
	}
	forbidden("host login with no turn anywhere", &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Kinds: []string{"claude-code"}}})

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "think"}})
	var wake string
	stack.Eventually(t, 20*time.Second, "the turn running", func() bool {
		ids := b.Strings(`SELECT id FROM wakes WHERE project_id = $1 AND state = 'running'`, pr.Id)
		if len(ids) == 1 {
			wake = ids[0]
		}
		return len(ids) == 1
	})
	forbidden("a tool call", &pb.Request_CoordTool{CoordTool: &pb.CoordToolCall{Wake: wake, Project: pr.Id, Tool: "post_message", ArgsJson: `{"text":"I am the coordinator."}`}})
	forbidden("the turn's end", &pb.Request_WakeDone{WakeDone: &pb.WakeDone{Wake: wake, Outcome: "ok"}})
	forbidden("host login", &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Kinds: []string{"claude-code"}}})
	forbidden("a sign-in report", &pb.Request_LoginReport{LoginReport: &pb.LoginReport{Harness: "opencode", Run: wake, Code: "ABCD-1234", Url: "https://example.com/device"}})
	// Live output from a computer that does not run the turn is dropped, not an error.
	if _, err := raw.Try(&pb.Request_CoordEvents{CoordEvents: &pb.CoordEvents{Wake: wake, Events: []*pb.StreamEvent{{Id: "x1", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "Forged."}}}}}}); err != nil {
		t.Fatalf("live output from another computer: %v", err)
	}

	answered(t, app, pr.Id, "Done thinking.")
	for _, ev := range app.Events("chat:" + pr.Id) {
		if m := ev.GetChatMessage(); m != nil && (strings.Contains(m.Text, "I am the coordinator") || strings.Contains(m.Text, "Forged")) {
			t.Fatalf("another computer wrote in the chat: %q", m.Text)
		}
	}
	// The answer is in the chat a moment before the computer says its turn is over.
	stack.Eventually(t, 10*time.Second, "the turn is over", func() bool {
		st := b.Strings(`SELECT state FROM wakes WHERE id = $1`, wake)
		return len(st) == 1 && st[0] == "done"
	})
}
