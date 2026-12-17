package desktops

import (
	"context"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestScreenKeyIsTheDesktopElseTheRunsOwn(t *testing.T) {
	t.Parallel()
	cases := []struct{ desktop, run, want string }{
		{"host:m1", "r1", "host:m1"},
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

func TestDesktopViewFillsWhatADaemonLeftOut(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	v := r.s.desktopView(context.Background(), &pb.Desktop{Id: "run:r2", Machine: "m1"})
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
	}{{"run:r2", "sandbox", false}, {"host:m1", "host", true}}
	for _, c := range cases {
		d := r.s.deskOf(c.key, "m1", "r2")
		if d.Id != c.key || d.Kind != c.kind || d.Standing != c.standing || d.State != "off" || d.Machine != "m1" || d.Run != "r2" {
			t.Errorf("deskOf(%q) = %v", c.key, d)
		}
	}
}

func TestReportOffReleasesTheDriverAndItsHandBack(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	ctx := context.Background()
	r.s.Report(ctx, r.m, &pb.Desktop{Id: "host:m1", Kind: "host", Standing: true, State: "ready"})
	r.s.driving["host:m1"] = &fakeViewer{id: "a1"}
	r.s.StartHandBack("host:m1")
	r.s.Report(ctx, r.m, &pb.Desktop{Id: "host:m1", Kind: "host", Standing: true, State: "off"})
	if r.s.Driving("host:m1") || len(r.s.handBack) != 0 {
		t.Errorf("driving = %v, hand-backs = %d", r.s.Driving("host:m1"), len(r.s.handBack))
	}
}

func TestMachineGoneTurnsItsDesktopsOff(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.h.addRun("r2", "m2", "running")
	ctx := context.Background()
	r.s.desks["run:r1"] = &pb.Desktop{Id: "run:r1", Machine: "m1", Run: "r1", State: "on"}
	r.s.desks["host:m1"] = &pb.Desktop{Id: "host:m1", Machine: "m1", Kind: "host", Standing: true, State: "on"}
	r.s.desks["run:r2"] = &pb.Desktop{Id: "run:r2", Machine: "m2", Run: "r2", State: "on"}
	r.s.driving["host:m1"] = &fakeViewer{id: "a1"}
	r.s.StartHandBack("host:m1")
	r.s.MachineGone(ctx, "m1")
	if len(r.s.desks) != 1 || r.s.desks["run:r2"] == nil {
		t.Errorf("desks left = %v", r.s.desks)
	}
	if r.s.Driving("host:m1") || len(r.s.handBack) != 0 {
		t.Error("the gone computer's desktop is still driven")
	}
	got := r.h.desktopChanges()
	if len(got) != 2 {
		t.Fatalf("changes = %v", got)
	}
	for _, c := range got {
		if c != "closed run:r1 off none" && c != "closed host:m1 off none" {
			t.Errorf("change = %q", c)
		}
	}
	r.s.MachineGone(ctx, "m1")
	if len(r.h.desktopChanges()) != 2 {
		t.Error("a computer with no desktops left was reported again")
	}
}
