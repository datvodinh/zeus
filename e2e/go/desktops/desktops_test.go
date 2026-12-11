package desktops

import (
	"errors"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerDesktop = `{"rules":[
 {"match":["start: browse"],"steps":[
   {"mcp":"computer_screenshot","args":{}},
   {"sleep_ms":3000},
   {"mcp":"computer_type","args":{"text":"from the agent"}},
   {"text":"Browsed."}]}
]}`

func desktopEvent(app *stack.App, what string, f func(*pb.DesktopChanged) bool) *pb.DesktopChanged {
	return app.Wait("fleet", 60*time.Second, what, func(ev *pb.StreamEvent) bool {
		c := ev.GetDesktopChanged()
		return c != nil && f(c)
	}).GetDesktopChanged()
}

// There is no standing sandbox: a computer that runs desktops lists none until an agent boots one, and opening one
// from Machines is refused. Its real screen is the only screen a person opens.
func TestNoStandingSandbox(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")
	b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer"})
	kit.NewProject(t, app, "Desk")

	ms := app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().Machines
	if len(ms) != 1 || !ms[0].GetScreen().GetSandbox() {
		t.Fatalf("machine screen %+v", ms)
	}
	machine := ms[0].Id
	if list := app.Do(&pb.Request_DesktopList{DesktopList: &pb.DesktopList{Machine: machine}}).GetDesktops().Desktops; len(list) != 0 {
		t.Fatalf("desktops %+v, want none until an agent boots one", list)
	}
	var re *stack.RPCError
	if _, err := app.Try(&pb.Request_DesktopOpen{DesktopOpen: &pb.DesktopOpen{Machine: machine, Kind: "sandbox"}}); !errors.As(err, &re) || re.Code != "bad_request" {
		t.Fatalf("opening a standing sandbox: %v", err)
	}
	if _, err := app.Try(&pb.Request_DesktopOpen{DesktopOpen: &pb.DesktopOpen{Machine: machine}}); err == nil {
		t.Fatal("a computer with no real screen opened one")
	}
	for _, ev := range app.Events("fleet") {
		if c := ev.GetDesktopChanged(); c != nil && strings.HasPrefix(c.Desktop.Id, "sandbox:") {
			t.Fatalf("a standing sandbox was announced: %+v", c.Desktop)
		}
	}
}

// Any agent on a computer that runs desktops has the computer tools: a code thread's desktop boots at its first call,
// shows in the computer's desktops with its thread, refuses a person's control, and closes with its run.
func TestAgentDesktopBootsAtFirstCall(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Web")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerDesktop, Idle: 2 * time.Second})

	th := kit.StartThread(t, app, pr.Id, "start: browse")
	ready := desktopEvent(app, "agent desktop ready", func(c *pb.DesktopChanged) bool {
		return strings.HasPrefix(c.Desktop.Id, "run:") && c.Desktop.State == "ready"
	})
	d := ready.Desktop
	if d.Thread != th.Id || d.ThreadTitle != "start: browse" || d.Title != "start: browse" || d.Driver != "agent" || d.Standing || d.DriverHarness != "claude-code" {
		t.Fatalf("agent desktop %+v", d)
	}
	var re *stack.RPCError
	if _, err := app.Try(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: d.Id, TakeOver: true}}); !errors.As(err, &re) || re.Reason != "agent_desktop" {
		t.Fatalf("taking over an agent's desktop: %v", err)
	}
	kit.WaitFinished(t, app, th.Id, 1)
	var typed bool
	for _, c := range kit.Calls(m.Calls(), "mcp") {
		typed = typed || (c["tool"] == "computer_type" && c["images"].(float64) == 1)
	}
	if !typed {
		t.Fatal("the agent never typed")
	}
	stack.Eventually(t, 30*time.Second, "the agent's desktop closes with its run", func() bool {
		for _, ev := range app.Events("fleet") {
			if c := ev.GetDesktopChanged(); c != nil && c.Desktop.Id == d.Id && c.Desktop.State == "off" {
				return true
			}
		}
		return false
	})
}
