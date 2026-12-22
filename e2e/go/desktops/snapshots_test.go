package desktops

import (
	"errors"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func canSnap() *pb.Machine {
	return &pb.Machine{Os: "linux", Harnesses: []string{"claude-code"}, Screen: &pb.MachineScreen{Snapshots: &pb.ScreenSnapshots{State: "off"}}}
}

// snapComputer pairs a computer and takes its place with a daemon the test drives, saying these facts in its hello.
func snapComputer(t *testing.T, b *stack.Broker, app *stack.App, name string, facts *pb.Machine) (string, *stack.RawDaemon) {
	t.Helper()
	m := b.Pair(app, stack.MachineOpts{Name: name, Role: "computer"})
	m.Proc.Stop()
	app.Wait("fleet", 20*time.Second, name+" offline", func(ev *pb.StreamEvent) bool {
		return ev.Kind == "computer.offline" && ev.GetComputer().GetMachine().GetName() == name
	})
	raw := m.RawWith(b, facts)
	return machineNamed(t, app, name).Id, raw
}

func snapDecide(app *stack.App, machine string, on bool) error {
	_, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: machine, Decision: "update", ScreenSnapshots: &on}})
	return err
}

func snapRow(t *testing.T, app *stack.App, machine, what string, ok func(*pb.ScreenSnapshots) bool) {
	t.Helper()
	app.Wait("fleet", 20*time.Second, what, func(ev *pb.StreamEvent) bool {
		return ev.GetComputer().GetMachine().GetId() == machine && ok(ev.GetComputer().GetMachine().GetScreen().GetSnapshots())
	})
}

func (s snapWatch) count() int {
	n := 0
	for _, f := range s.app.Frames() {
		if f.Desktop == s.desktop && f.Thumb && len(f.Jpeg) > 0 {
			n++
		}
	}
	return n
}

type snapWatch struct {
	app     *stack.App
	desktop string
}

func snapPicture(raw *stack.RawDaemon, desktop string, b byte) {
	raw.Do(&pb.Request_ScreenFrame{ScreenFrame: &pb.ScreenFrame{Desktop: desktop, Jpeg: []byte{0xff, 0xd8, b}, Width: 4, Height: 3}})
}

// Pictures of a computer's own screen take your passkey to turn on and start neither the remote desktop nor the
// real screen. The newest reaches a watching app at once, then each new one. Off needs no passkey, empties the row
// and drops a picture that comes after.
func TestSnapshotsSwitchAndPictures(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	app.Subscribe("fleet")
	id, raw := snapComputer(t, b, app, "desk", canSnap())
	b.SQL(`UPDATE web_sessions SET stepup_at = NULL`)
	row := machineNamed(t, app, "desk").GetScreen()
	if s := row.GetSnapshots(); s.GetState() != "off" || s.GetStillMs() != 0 {
		t.Fatalf("pictures before they are on: %v", s)
	}

	refusedFor(t, snapDecide(app, id, true), "passkey", "turned on without the passkey")
	kit.StepUp(t, br)
	if err := snapDecide(app, id, true); err != nil {
		t.Fatal(err)
	}
	select {
	case sw := <-raw.Switches:
		if !sw.On {
			t.Fatal("the computer was told off")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the computer was not told to take pictures")
	}
	snapRow(t, app, id, "on, no picture yet", func(s *pb.ScreenSnapshots) bool { return s.GetState() == "on" && s.GetStillMs() == 0 })
	row = machineNamed(t, app, "desk").GetScreen()
	if row.GetRemote() != nil || row.GetHostOn() || row.GetAgentsOnHost() {
		t.Fatalf("pictures turned on more than themselves: %v", row)
	}

	desktop := "snapshot:" + id
	snapPicture(raw, desktop, 1)
	snapRow(t, app, id, "a picture on the row", func(s *pb.ScreenSnapshots) bool { return s.GetState() == "on" && s.GetStillMs() > 0 })
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Desktop: desktop, On: true, Thumb: true}})
	w := snapWatch{app, desktop}
	stack.Eventually(t, 10*time.Second, "the newest at once", func() bool { return w.count() == 1 })
	snapPicture(raw, desktop, 2)
	stack.Eventually(t, 10*time.Second, "the next", func() bool { return w.count() == 2 })

	if err := snapDecide(app, id, false); err != nil {
		t.Fatalf("turned off needs no passkey: %v", err)
	}
	snapRow(t, app, id, "off with no picture", func(s *pb.ScreenSnapshots) bool { return s.GetState() == "off" && s.GetStillMs() == 0 })
	select {
	case sw := <-raw.Switches:
		if sw.On {
			t.Fatal("the computer was told on")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the computer was not told to stop")
	}
	snapPicture(raw, desktop, 3)
	time.Sleep(time.Second)
	if w.count() != 2 {
		t.Fatalf("a late picture reached the watcher: %d", w.count())
	}
	if s := machineNamed(t, app, "desk").GetScreen().GetSnapshots(); s.GetState() != "off" || s.GetStillMs() != 0 {
		t.Fatalf("a late picture came back on the row: %v", s)
	}

	kit.StepUp(t, br)
	if err := snapDecide(app, id, true); err != nil {
		t.Fatal(err)
	}
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Desktop: desktop, On: true, Thumb: true}})
	time.Sleep(time.Second)
	if w.count() != 2 {
		t.Fatalf("an old picture came back with the switch: %d", w.count())
	}
}

// A computer that says it cannot take pictures shows why on its row, and turning them on is refused with that reason.
func TestSnapshotsThatCannotShowWhy(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	app.Subscribe("fleet")
	facts := canSnap()
	facts.Screen.Snapshots = &pb.ScreenSnapshots{State: "unavailable", Reason: "wayland"}
	id, _ := snapComputer(t, b, app, "wl", facts)
	if s := machineNamed(t, app, "wl").GetScreen().GetSnapshots(); s.GetState() != "unavailable" || s.GetReason() != "wayland" {
		t.Fatalf("the row: %v", s)
	}
	kit.StepUp(t, br)
	unavailable(t, snapDecide(app, id, true), "wayland", "turned on")

	old, _ := snapComputer(t, b, app, "old", &pb.Machine{Os: "linux", Harnesses: []string{"claude-code"}})
	if s := machineNamed(t, app, "old").GetScreen().GetSnapshots(); s != nil {
		t.Fatalf("a daemon that says nothing has a row: %v", s)
	}
	unavailable(t, snapDecide(app, old, true), "platform", "turned on for a daemon without them")
}

// A daemon can only send a picture of its own screen, whatever computer the desktop names, and its newest picture
// stays on the row while it is away. After a restart the broker has no picture but still says when it was taken, so a
// phone keeps its copy, until the switch goes off.
func TestSnapshotsBelongToTheirSender(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	app.Subscribe("fleet")
	idA, rawA := snapComputer(t, b, app, "a", canSnap())
	idB, _ := snapComputer(t, b, app, "b", canSnap())
	kit.StepUp(t, br)
	for _, id := range []string{idA, idB} {
		if err := snapDecide(app, id, true); err != nil {
			t.Fatal(err)
		}
	}
	snapPicture(rawA, "snapshot:"+idB, 1)
	snapRow(t, app, idA, "the sender's own picture", func(s *pb.ScreenSnapshots) bool { return s.GetStillMs() > 0 })
	if s := machineNamed(t, app, "b").GetScreen().GetSnapshots(); s.GetStillMs() != 0 {
		t.Fatalf("a computer planted a picture on another: %v", s)
	}

	rawA.Close()
	snapRow(t, app, idA, "away, the picture kept", func(s *pb.ScreenSnapshots) bool {
		return s.GetState() == "unavailable" && s.GetReason() == "away" && s.GetStillMs() > 0
	})

	taken := machineNamed(t, app, "a").GetScreen().GetSnapshots().GetStillMs()
	b.Restart()
	back := br.Open()
	if s := machineNamed(t, back, "a").GetScreen().GetSnapshots(); s.GetReason() != "away" || s.GetStillMs() != taken {
		t.Fatalf("after a restart the row says %v, want the picture of %d", s, taken)
	}
	back.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Desktop: "snapshot:" + idA, On: true, Thumb: true}})
	if err := snapDecide(back, idA, false); err != nil {
		t.Fatal(err)
	}
	kit.StepUp(t, br)
	if err := snapDecide(back, idA, true); err != nil {
		t.Fatal(err)
	}
	if s := machineNamed(t, back, "a").GetScreen().GetSnapshots(); s.GetStillMs() != 0 {
		t.Fatalf("an old picture's time outlived the switch: %v", s)
	}
	if n := (snapWatch{back, "snapshot:" + idA}).count(); n != 0 {
		t.Fatalf("the broker still had %d pictures after a restart", n)
	}
}

// Only the workspace's own owner watches or switches its computers' pictures: another workspace on the same broker
// gets nothing and cannot turn them on.
func TestSnapshotsStayInTheirWorkspace(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Args: []string{"-workspaces=true"}})
	br, app := b.Owner()
	app.Subscribe("fleet")
	link := b.AddWorkspace("Riley's")
	riley := b.NewBrowser()
	if st, _ := riley.Register("Riley", link); st != 200 {
		t.Fatalf("second workspace: %d", st)
	}
	theirs := riley.Open()
	theirs.Subscribe("fleet")

	id, raw := snapComputer(t, b, app, "desk", canSnap())
	kit.StepUp(t, br)
	if err := snapDecide(app, id, true); err != nil {
		t.Fatal(err)
	}
	desktop := "snapshot:" + id
	theirs.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Desktop: desktop, On: true, Thumb: true}})
	app.Do(&pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Desktop: desktop, On: true, Thumb: true}})
	snapPicture(raw, desktop, 1)
	mine := snapWatch{app, desktop}
	stack.Eventually(t, 10*time.Second, "the owner's picture", func() bool { return mine.count() == 1 })
	time.Sleep(time.Second)
	if n := (snapWatch{theirs, desktop}).count(); n != 0 {
		t.Fatalf("another workspace got %d pictures", n)
	}
	kit.StepUp(t, riley)
	err := snapDecide(theirs, id, true)
	var re *stack.RPCError
	if !errors.As(err, &re) || re.Code != "not_found" {
		t.Fatalf("another workspace turned it on: %v", err)
	}
}
