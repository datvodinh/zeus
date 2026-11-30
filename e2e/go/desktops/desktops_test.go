package desktops

import (
	"bytes"
	"errors"
	"image/jpeg"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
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

// A computer's standing desktop: listed off until you open it, then booted, watched as thumbnails and full frames,
// driven by you (input refused before Control), and handed back by the broker once the app goes to the background.
func TestStandingDesktop(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-hand-back", "2s"}})
	_, app := b.Owner()
	kit.NewProject(t, app, "Desk")
	b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer"})

	ms := app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().Machines
	if len(ms) != 1 || !ms[0].GetScreen().GetSandbox() {
		t.Fatalf("machine screen %+v", ms)
	}
	machine := ms[0].Id
	list := app.Do(&pb.Request_DesktopList{DesktopList: &pb.DesktopList{Machine: machine}}).GetDesktops().Desktops
	if len(list) != 1 || list[0].Id != "sandbox:"+machine || !list[0].Standing || list[0].State != "off" || list[0].Title != "Sandbox" || list[0].Driver != "none" {
		t.Fatalf("desktops %+v", list)
	}
	id := list[0].Id
	if _, err := app.Try(&pb.Request_DesktopOpen{DesktopOpen: &pb.DesktopOpen{Machine: machine, Kind: "host"}}); err == nil {
		t.Fatal("the real screen opened while it is off")
	}
	open := app.Do(&pb.Request_DesktopOpen{DesktopOpen: &pb.DesktopOpen{Machine: machine, Kind: "sandbox"}}).GetDesktop()
	if open.Id != id || open.State != "booting" {
		t.Fatalf("opened %+v", open)
	}
	desktopEvent(app, "desktop ready", func(c *pb.DesktopChanged) bool {
		return c.Desktop.Id == id && c.Desktop.State == "ready" && c.Desktop.Width == 1280 && c.Reason == "opened"
	})

	// Thumbnails for the Screen list, then the full view.
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Desktop: id, On: true, Thumb: true}})
	stack.Eventually(t, 20*time.Second, "thumbnails", func() bool {
		for _, f := range app.Frames() {
			if f.Thumb && f.Desktop == id {
				img, err := jpeg.Decode(bytes.NewReader(f.Jpeg))
				return err == nil && img.Bounds().Dx() == 320
			}
		}
		return false
	})
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Desktop: id, On: false, Thumb: true}})
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Desktop: id, On: true, Frames: true}})
	full := func() *pb.ScreenFrame {
		fs := app.Frames()
		for _, f := range slices.Backward(fs) {
			if !f.Thumb && f.Desktop == id {
				return f
			}
		}
		return nil
	}
	stack.Eventually(t, 20*time.Second, "full frames", func() bool { f := full(); return f != nil && f.Width == 1280 })
	before := full().Jpeg

	var re *stack.RPCError
	if _, err := app.Try(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Desktop: id, Action: "type", Text: "x"}}); !errors.As(err, &re) || re.Code != "conflict" {
		t.Fatalf("input before Control: %v", err)
	}
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: id, TakeOver: true}})
	desktopEvent(app, "you drive", func(c *pb.DesktopChanged) bool {
		return c.Desktop.Id == id && c.Desktop.Driver == "you" && c.Reason == "driver"
	})
	app.Do(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Desktop: id, Action: "type", Text: "signed in"}})
	app.Do(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Desktop: id, Action: "key", Text: "esc", Mods: []string{"ctrl"}}})
	app.Do(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Desktop: id, Action: "drag", X: 100, Y: 100, ToX: 400, ToY: 300}})
	stack.Eventually(t, 20*time.Second, "the screen shows your input", func() bool { f := full(); return f != nil && !bytes.Equal(f.Jpeg, before) })

	// The app goes to the background: the broker hands back after the grace time.
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: id, Background: true}})
	desktopEvent(app, "handed back", func(c *pb.DesktopChanged) bool {
		return c.Desktop.Id == id && c.Desktop.Driver == "none" && c.Reason == "timeout"
	})
	if _, err := app.Try(&pb.Request_ScreenInput{ScreenInput: &pb.ScreenInput{Desktop: id, Action: "type", Text: "x"}}); err == nil {
		t.Fatal("input accepted after the hand-back")
	}

	app.Do(&pb.Request_DesktopClose{DesktopClose: &pb.DesktopClose{Desktop: id}})
	desktopEvent(app, "desktop closed", func(c *pb.DesktopChanged) bool {
		return c.Desktop.Id == id && c.Desktop.State == "off" && c.Reason == "closed"
	})
	list = app.Do(&pb.Request_DesktopList{DesktopList: &pb.DesktopList{Machine: machine}}).GetDesktops().Desktops
	if len(list) != 1 || list[0].State != "off" {
		t.Fatalf("after close %+v", list)
	}
}

// Any agent on a computer that runs desktops has the computer tools: a code thread's desktop boots at its first call,
// shows in the computer's desktops with its thread, and the agent waits while you drive it by its desktop id.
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
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: d.Id, TakeOver: true}})
	time.Sleep(5 * time.Second)
	for _, c := range kit.Calls(m.Calls(), "mcp") {
		if c["tool"] == "computer_type" {
			t.Fatal("the agent typed while you drove")
		}
	}
	app.Do(&pb.Request_ScreenControl{ScreenControl: &pb.ScreenControl{Desktop: d.Id, TakeOver: false}})
	kit.WaitFinished(t, app, th.Id, 1)
	var typed bool
	for _, c := range kit.Calls(m.Calls(), "mcp") {
		typed = typed || (c["tool"] == "computer_type" && c["images"].(float64) == 1)
	}
	if !typed {
		t.Fatal("the agent never typed after you handed back")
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
