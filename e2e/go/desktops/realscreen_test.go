package desktops

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// startHost starts a computer thread as asked: with a desktop of its own, or on the real screen.
const startHost = `{"rules":[
 {"match":["chat.message","start: screen"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"computer","real_screen":true}}}]}
]}`

const workerHost = `{"rules":[
 {"match":["start: screen"],"steps":[
   {"mcp":"computer_screenshot","args":{}},
   {"sleep_ms":4000},
   {"mcp":"computer_type","args":{"text":"from the agent"}},
   {"text":"Typed on the real screen."}]}
]}`

// xvfb starts a private X display for the test to stand in for a computer's real screen.
func xvfb(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("Xvfb"); err != nil {
		t.Skip("needs Xvfb")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("Xvfb", "-displayfd", "3", "-screen", "0", "1024x700x24", "-nolisten", "tcp")
	cmd.ExtraFiles = []*os.File{w}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	n, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		t.Fatalf("Xvfb display: %v", err)
	}
	return ":" + strings.TrimSpace(n)
}

func machineScreen(t *testing.T, app *stack.App) (string, *pb.MachineScreen) {
	t.Helper()
	var ms []*pb.Machine
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().Machines {
		// The computer that runs the coordinator is not the one under test.
		if m.Role != "coordinator" {
			ms = append(ms, m)
		}
	}
	if len(ms) != 1 {
		t.Fatalf("machines %+v", ms)
	}
	return ms[0].Id, ms[0].GetScreen()
}

func refusedFor(t *testing.T, err error, reason, what string) {
	t.Helper()
	var re *stack.RPCError
	if !errors.As(err, &re) || re.Code != "forbidden" || re.Reason != reason {
		t.Fatalf("%s: %v", what, err)
	}
}

// A computer's real screen is yours and the agents' from the moment you add it. Turned off it stays off, and turning it on
// takes your passkey. A computer thread whose task needs it drives it instead of a desktop of its own, waits while you
// drive, and gives it back when its run ends.
func TestRealScreen(t *testing.T) {
	display := xvfb(t)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-hand-back", "2s"}})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Desk")
	b.StartCoordinator(startHost)
	m := b.Pair(app, stack.MachineOpts{
		Name: "desk", Role: "computer", Scenario: workerHost, Idle: 2 * time.Second,
		HostScreen: "uv run --quiet --project " + filepath.Join(stack.Root, "worker", "sandbox") + " python -m sandbox host --display " + display,
	})

	machine, sc := machineScreen(t, app)
	if !sc.Sandbox || !sc.Host || !sc.HostOn || !sc.AgentsOnHost {
		t.Fatalf("screen %+v, want all of it allowed", sc)
	}
	// Approving the computer stepped this session up; off needs no passkey, on again must ask afresh.
	b.SQL(`UPDATE web_sessions SET stepup_at = NULL`)
	on, off := true, false
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machine, Decision: "update", HostScreen: &off}})
	if _, sc = machineScreen(t, app); sc.HostOn || sc.AgentsOnHost {
		t.Fatalf("after turning off %+v", sc)
	}
	host := "host:" + machine
	var listed *pb.Desktop
	for _, d := range app.Do(&pb.Request_DesktopList{DesktopList: &pb.DesktopList{Machine: machine}}).GetDesktops().Desktops {
		if d.Id == host {
			listed = d
		}
	}
	if listed == nil || listed.Kind != "host" || listed.State != "off" || listed.Title != "Real screen" {
		t.Fatalf("real screen listed as %+v", listed)
	}
	_, err := app.Try(&pb.Request_DesktopOpen{DesktopOpen: &pb.DesktopOpen{Machine: machine, Kind: "host"}})
	refusedFor(t, err, "host_off", "opened while off")

	// Turning it on takes the passkey; agents need the screen on first.
	_, err = app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machine, Decision: "update", HostScreen: &on}})
	refusedFor(t, err, "passkey", "turned on without the passkey")
	kit.StepUp(t, br)
	if _, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machine, Decision: "update", AgentsOnHost: &on}}); err == nil {
		t.Fatal("agents allowed on a real screen that is off")
	}
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machine, Decision: "update", HostScreen: &on}})
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machine, Decision: "update", AgentsOnHost: &on}})
	if _, sc = machineScreen(t, app); !sc.HostOn || !sc.AgentsOnHost {
		t.Fatalf("after turning on %+v", sc)
	}

	open := app.Do(&pb.Request_DesktopOpen{DesktopOpen: &pb.DesktopOpen{Machine: machine, Kind: "host"}}).GetDesktop()
	if open.Id != host || open.Kind != "host" {
		t.Fatalf("opened %+v", open)
	}
	desktopEvent(app, "real screen ready", func(c *pb.DesktopChanged) bool {
		return c.Desktop.Id == host && c.Desktop.State == "ready" && c.Desktop.Width == 1024 && c.Desktop.Height == 700
	})

	// A computer thread whose task needs it gets the real screen, not a sandbox of its own.
	th := kit.StartThread(t, app, pr.Id, "start: screen")
	desktopEvent(app, "lent to the thread", func(c *pb.DesktopChanged) bool {
		return c.Desktop.Id == host && c.Desktop.Thread == th.Id && c.Desktop.Driver == "agent"
	})
	run := kit.RunsOf(t, app, th.Id)[0]
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: run.Id, On: true, Frames: true}})
	stack.Eventually(t, 20*time.Second, "the thread shows the real screen", func() bool {
		for _, f := range app.Frames() {
			if f.Run == run.Id && f.Desktop == "" && f.Width == 1024 {
				return true
			}
		}
		return false
	})
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Run: run.Id, TakeOver: true}})
	desktopEvent(app, "you drive the real screen", func(c *pb.DesktopChanged) bool {
		return c.Desktop.Id == host && c.Desktop.Driver == "you"
	})
	app.Do(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Run: run.Id, Action: "click", X: 500, Y: 300}})
	time.Sleep(5 * time.Second)
	for _, c := range kit.Calls(m.Calls(), "mcp") {
		if c["tool"] == "computer_type" {
			t.Fatal("the agent typed while you drove")
		}
	}
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Run: run.Id, TakeOver: false}})
	seen := len(app.Events("fleet"))
	kit.WaitFinished(t, app, th.Id, 1)
	var typed bool
	for _, c := range kit.Calls(m.Calls(), "mcp") {
		typed = typed || (c["tool"] == "computer_type" && c["images"].(float64) == 1)
	}
	if !typed {
		t.Fatal("the agent never typed on the real screen")
	}
	stack.Eventually(t, 30*time.Second, "given back when the run ends", func() bool {
		for _, ev := range app.Events("fleet")[seen:] {
			if c := ev.GetDesktopChanged(); c != nil && c.Desktop.Id == host && c.Desktop.Thread == "" && c.Desktop.State == "ready" {
				return true
			}
		}
		return false
	})
	for _, ev := range app.Events("fleet") {
		if c := ev.GetDesktopChanged(); c != nil && c.Desktop.Id == "run:"+run.Id {
			t.Fatal("the thread booted a sandbox of its own")
		}
	}

	// The app goes to the background while you drive: the broker hands the screen back after the grace time.
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: host, TakeOver: true}})
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: host, Background: true}})
	desktopEvent(app, "handed back", func(c *pb.DesktopChanged) bool {
		return c.Desktop.Id == host && c.Desktop.Driver == "none" && c.Reason == "timeout"
	})
	if _, err := app.Try(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Desktop: host, Action: "type", Text: "x"}}); err == nil {
		t.Fatal("input accepted after the hand-back")
	}

	// Turning the screen off closes it.
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machine, Decision: "update", HostScreen: &off}})
	desktopEvent(app, "real screen closed", func(c *pb.DesktopChanged) bool {
		return c.Desktop.Id == host && c.Desktop.State == "off"
	})
}
