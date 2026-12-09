package desktops

import (
	"context"
	"reflect"
	"testing"
	"time"

	"example.com/app/shared/common/who"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestDesktopIDs(t *testing.T) {
	t.Parallel()
	if standingID("m1") != "sandbox:m1" || HostID("m1") != "host:m1" {
		t.Errorf("ids = %q, %q", standingID("m1"), HostID("m1"))
	}
}

func TestScreenKeyIsTheDesktopElseTheRunsOwn(t *testing.T) {
	t.Parallel()
	cases := []struct{ desktop, run, want string }{
		{"sandbox:m1", "r1", "sandbox:m1"},
		{"host:m1", "", "host:m1"},
		{"", "r1", "run:r1"},
		{"", "", ""},
	}
	for _, c := range cases {
		if got := screenKey(c.desktop, c.run); got != c.want {
			t.Errorf("screenKey(%q, %q) = %q, want %q", c.desktop, c.run, got, c.want)
		}
	}
}

func TestPhysKeyOfARunLentTheRealScreenIsThatScreen(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	r.s.desks["host:m1"] = &pb.Desktop{Id: "host:m1", Kind: "host", Run: "r1"}
	r.s.desks["sandbox:m1"] = &pb.Desktop{Id: "sandbox:m1", Kind: "sandbox", Run: "r2"}
	for key, want := range map[string]string{
		"run:r1": "host:m1", "run:r2": "run:r2", "run:r9": "run:r9", "host:m1": "host:m1", "sandbox:m1": "sandbox:m1", "": "",
	} {
		if got := r.s.PhysKey(key); got != want {
			t.Errorf("PhysKey(%q) = %q, want %q", key, got, want)
		}
	}
}

func TestDeskWhereFindsARunsComputer(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	machine, run, err := r.s.deskWhere(context.Background(), "run:r1")
	if err != nil || machine != "m1" || run != "r1" {
		t.Errorf("deskWhere = %q, %q, %v", machine, run, err)
	}
}

func TestDeskWhereRefusesWhatIsNotADesktop(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	for _, key := range []string{"", "run:", "run:nope", "r1", "vm:m1", ":m1", "RUN:r1"} {
		_, _, err := r.s.deskWhere(context.Background(), key)
		wantCode(t, err, "not_found")
	}
}

func TestHostReadyOnlyGuardsTheRealScreen(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	for _, key := range []string{"run:r1", "sandbox:m1", ""} {
		if err := r.s.hostReady(context.Background(), key); err != nil {
			t.Errorf("hostReady(%q) = %v", key, err)
		}
	}
}

func TestDesktopViewFillsWhatADaemonLeftOut(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	v := r.s.desktopView(context.Background(), &pb.Desktop{Id: "sandbox:m1", Machine: "m1"})
	if v.State != "off" || v.Kind != "sandbox" || v.Driver != "none" || v.Title != "Sandbox" {
		t.Errorf("view = %v", v)
	}
	v = r.s.desktopView(context.Background(), &pb.Desktop{Id: "host:m1", Kind: "host", State: "on"})
	if v.Title != "Real screen" || v.Driver != "none" {
		t.Errorf("view = %v", v)
	}
	v = r.s.desktopView(context.Background(), &pb.Desktop{Id: "x", Title: "Mine", Width: 800, Height: 600, Standing: true})
	if v.Title != "Mine" || v.Width != 800 || v.Height != 600 || !v.Standing {
		t.Errorf("view = %v", v)
	}
}

func TestDesktopViewSaysWhoDrives(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	r.h.addRun("done", "m1", "done")
	r.h.addRun("starting", "m1", "starting")
	ctx := context.Background()
	cases := []struct {
		name          string
		d             *pb.Desktop
		you           bool
		driver, title string
		harness       string
	}{
		{"a live run drives its desktop", &pb.Desktop{Id: "run:r1", Run: "r1", State: "on"}, false, "agent", "Thread of r1", "claude"},
		{"a starting run drives too", &pb.Desktop{Id: "run:starting", Run: "starting", State: "booting"}, false, "agent", "Thread of starting", "claude"},
		{"a finished run does not", &pb.Desktop{Id: "run:done", Run: "done", State: "on"}, false, "none", "Thread of done", "claude"},
		{"no one drives a desktop that is off", &pb.Desktop{Id: "run:r1", Run: "r1", State: "off"}, false, "none", "Thread of r1", "claude"},
		{"a run that is gone", &pb.Desktop{Id: "run:gone", Run: "gone", State: "on"}, false, "none", "Sandbox", ""},
		{"you, once you took over", &pb.Desktop{Id: "run:r1", Run: "r1", State: "on"}, true, "you", "Thread of r1", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.you {
				r.s.driving[c.d.Id] = &fakeViewer{id: "a1"}
				defer delete(r.s.driving, c.d.Id)
			}
			v := r.s.desktopView(ctx, c.d)
			if v.Driver != c.driver || v.Title != c.title || v.DriverHarness != c.harness {
				t.Errorf("driver, title, harness = %q, %q, %q; want %q, %q, %q", v.Driver, v.Title, v.DriverHarness, c.driver, c.title, c.harness)
			}
		})
	}
	v := r.s.desktopView(ctx, &pb.Desktop{Id: "run:r1", Run: "r1", State: "on"})
	if v.Thread != "t-r1" || v.ThreadTitle != "Thread of r1" {
		t.Errorf("thread = %q %q", v.Thread, v.ThreadTitle)
	}
}

func TestDeskOfStandsInForADesktopThatHasNotReported(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	known := &pb.Desktop{Id: "run:r1", State: "on"}
	r.s.desks["run:r1"] = known
	if got := r.s.deskOf("run:r1", "m1", "r1"); got != known {
		t.Errorf("deskOf = %v, want the reported desktop", got)
	}
	cases := []struct {
		key, kind string
		standing  bool
	}{{"run:r2", "sandbox", false}, {"sandbox:m1", "sandbox", true}, {"host:m1", "host", true}}
	for _, c := range cases {
		d := r.s.deskOf(c.key, "m1", "r2")
		if d.Id != c.key || d.Kind != c.kind || d.Standing != c.standing || d.State != "off" || d.Machine != "m1" || d.Run != "r2" {
			t.Errorf("deskOf(%q) = %v", c.key, d)
		}
	}
}

func TestReportIgnoresWhatIsNotTheDaemonsOwn(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	ctx := context.Background()
	other := computers.NewMachine("m2", "two", &fakeLink{})
	r.s.Report(ctx, r.m, nil)
	r.s.Report(ctx, r.m, &pb.Desktop{State: "on"})
	r.s.Report(ctx, other, &pb.Desktop{Id: "run:r1", State: "on"})
	r.s.Report(ctx, r.m, &pb.Desktop{Id: "run:unknown", State: "on"})
	r.s.Report(ctx, r.m, &pb.Desktop{Id: "bogus", State: "on"})
	if len(r.s.desks) != 0 || len(r.h.events) != 0 {
		t.Errorf("desks = %v, events = %v", r.s.desks, r.h.desktopChanges())
	}
}

func TestReportTellsTheAppsWhenADesktopChanges(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	ctx := context.Background()
	r.s.Report(ctx, r.m, &pb.Desktop{Id: "run:r1", Run: "r1", State: "booting", Machine: "spoofed"})
	if got := r.s.desks["run:r1"].Machine; got != "m1" {
		t.Errorf("machine = %q, want the one the run is on", got)
	}
	r.s.Report(ctx, r.m, &pb.Desktop{Id: "run:r1", Run: "r1", State: "on", Width: 800, Height: 600})
	r.s.Report(ctx, r.m, &pb.Desktop{Id: "run:r1", Run: "r1", State: "on", Width: 800, Height: 600})
	r.s.Report(ctx, r.m, &pb.Desktop{Id: "run:r1", Run: "r1", State: "on", Width: 1024, Height: 768})
	r.s.Report(ctx, r.m, &pb.Desktop{Id: "run:r1", Run: "r1", State: "off"})
	want := []string{
		"opened run:r1 booting agent", "opened run:r1 on agent", "opened run:r1 on agent", "closed run:r1 off none",
	}
	if got := r.h.desktopChanges(); !reflect.DeepEqual(got, want) {
		t.Errorf("changes = %v, want %v", got, want)
	}
	if _, ok := r.s.desks["run:r1"]; ok {
		t.Error("an agent's desktop that went off is still listed")
	}
	if r.h.events[0].stream != "fleet" {
		t.Errorf("stream = %q", r.h.events[0].stream)
	}
}

func TestReportOffReleasesTheDriverAndItsHandBack(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	ctx := context.Background()
	r.s.Report(ctx, r.m, &pb.Desktop{Id: "run:r1", Run: "r1", State: "on"})
	r.s.driving["run:r1"] = &fakeViewer{id: "a1"}
	r.s.StartHandBack("run:r1")
	r.s.Report(ctx, r.m, &pb.Desktop{Id: "run:r1", Run: "r1", State: "off"})
	if r.s.Driving("run:r1") || len(r.s.handBack) != 0 {
		t.Errorf("driving = %v, hand-backs = %d", r.s.Driving("run:r1"), len(r.s.handBack))
	}
}

func TestMachineGoneTurnsItsDesktopsOff(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.h.addRun("r2", "m2", "running")
	ctx := context.Background()
	r.s.desks["run:r1"] = &pb.Desktop{Id: "run:r1", Machine: "m1", Run: "r1", State: "on"}
	r.s.desks["sandbox:m1"] = &pb.Desktop{Id: "sandbox:m1", Machine: "m1", Standing: true, State: "on"}
	r.s.desks["run:r2"] = &pb.Desktop{Id: "run:r2", Machine: "m2", Run: "r2", State: "on"}
	r.s.driving["run:r1"] = &fakeViewer{id: "a1"}
	r.s.StartHandBack("run:r1")
	r.s.MachineGone(ctx, "m1")
	if len(r.s.desks) != 1 || r.s.desks["run:r2"] == nil {
		t.Errorf("desks left = %v", r.s.desks)
	}
	if r.s.Driving("run:r1") || len(r.s.handBack) != 0 {
		t.Error("the gone computer's desktop is still driven")
	}
	got := r.h.desktopChanges()
	if len(got) != 2 {
		t.Fatalf("changes = %v", got)
	}
	for _, c := range got {
		if c != "closed run:r1 off none" && c != "closed sandbox:m1 off none" {
			t.Errorf("change = %q", c)
		}
	}
	r.s.MachineGone(ctx, "m1")
	if len(r.h.desktopChanges()) != 2 {
		t.Error("a computer with no desktops left was reported again")
	}
}

func TestCloseTellsTheDaemonAndAuditsIt(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	if err := r.s.Close(context.Background(), who.Identity{UserID: "u1"}, "run:r1"); err != nil {
		t.Fatal(err)
	}
	evs := r.link.all()
	if len(evs) != 1 || evs[0].GetDesktopClose().GetDesktop() != "run:r1" {
		t.Errorf("pushed %v", evs)
	}
	if len(r.h.audits) != 1 || r.h.audits[0].actor != "u1" || r.h.audits[0].action != "desktop.close" {
		t.Errorf("audits = %v", r.h.audits)
	}
}

func TestCloseRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	r.h.addRun("far", "m9", "running")
	wantCode(t, r.s.Close(context.Background(), who.Identity{}, "run:nope"), "not_found")
	wantCode(t, r.s.Close(context.Background(), who.Identity{}, "desk"), "not_found")
	wantCode(t, r.s.Close(context.Background(), who.Identity{}, "run:far"), "unavailable")
	if len(r.h.audits) != 0 || len(r.link.all()) != 0 {
		t.Errorf("a refused close was audited or sent: %v %v", r.h.audits, r.link.all())
	}
}
