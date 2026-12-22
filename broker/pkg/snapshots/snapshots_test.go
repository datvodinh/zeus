package snapshots

import (
	"context"
	"sync"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

type hostStub struct{ changed int }

func (h *hostStub) Audit(context.Context, string, string, any) {}
func (h *hostStub) Changed(context.Context, string)            { h.changed++ }

type viewer struct {
	mu  sync.Mutex
	id  string
	got []*pb.Event
}

func (v *viewer) ViewerID() string { return v.id }
func (v *viewer) Push(_ context.Context, ev *pb.Event) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.got = append(v.got, ev)
	return nil
}

func (v *viewer) count() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return len(v.got)
}

// service has the facts of the table's machines, and the switch's state in a variable the test flips.
func service(on *bool) *Service {
	s := New(nil, nil, nil, nil, &hostStub{})
	s.facts = func(_ context.Context, machine string) (computers.Facts, bool) {
		if machine != "m" && machine != "other" {
			return computers.Facts{}, false
		}
		return computers.Facts{Snapshots: true, SnapshotsOn: *on}, true
	}
	s.setOn = func(_ context.Context, _ string, v bool) error { *on = v; return nil }
	s.stamp = func(context.Context, string, int64) error { return nil }
	return s
}

func frame(b byte) *pb.ScreenFrame { return &pb.ScreenFrame{Desktop: "snapshot:m", Jpeg: []byte{b}} }

func TestTheRowSaysWhereThePicturesStand(t *testing.T) {
	t.Parallel()
	can := computers.Facts{Snapshots: true}
	on := can
	on.SnapshotsOn = true
	taken := on
	taken.SnapshotsStillMs = 5
	for _, c := range []struct {
		name          string
		f             computers.Facts
		online        bool
		live          *live
		state, reason string
		still         bool
		nilRow        bool
	}{
		{name: "an old daemon", f: computers.Facts{}, online: true, nilRow: true},
		{name: "cannot", f: computers.Facts{SnapshotsWhy: "wayland"}, online: true, state: "unavailable", reason: "wayland"},
		{name: "off", f: can, online: true, state: "off"},
		{name: "off keeps no picture", f: can, online: true, live: &live{still: &pb.ScreenFrame{}}, state: "off"},
		{name: "on, nothing yet", f: on, online: true, state: "on"},
		{name: "on with a picture", f: on, online: true, live: &live{state: "on", still: &pb.ScreenFrame{}}, state: "on", still: true},
		{name: "away keeps the picture", f: on, live: &live{still: &pb.ScreenFrame{}}, state: "unavailable", reason: "away", still: true},
		{name: "after a restart, when it was taken", f: taken, online: true, state: "on", still: true},
		{name: "after a restart, away", f: taken, state: "unavailable", reason: "away", still: true},
		{name: "the daemon says no display", f: on, online: true, live: &live{state: "unavailable", reason: "display"}, state: "unavailable", reason: "display"},
	} {
		s := service(new(bool))
		if c.live != nil {
			s.live["m"] = c.live
		}
		r := s.View("m", c.f, c.online)
		if c.nilRow {
			if r != nil {
				t.Errorf("%s: %v, want none", c.name, r)
			}
			continue
		}
		if r.GetState() != c.state || r.GetReason() != c.reason || (r.GetStillMs() != 0) != c.still && c.f.SnapshotsOn {
			t.Errorf("%s: %v, want %s (%s), still %v", c.name, r, c.state, c.reason, c.still)
		}
		if !c.f.SnapshotsOn && r.GetStillMs() != 0 {
			t.Errorf("%s: a picture on a row that is off", c.name)
		}
	}
}

func TestAPictureIsDroppedWhileTheSwitchIsOff(t *testing.T) {
	t.Parallel()
	on := false
	s := service(&on)
	v := &viewer{id: "v"}
	s.Watch(t.Context(), v, "m", true)
	s.Still(t.Context(), "m", frame(1))
	if s.live["m"] != nil || v.count() != 0 {
		t.Fatal("a picture was kept or sent while the switch was off")
	}
	on = true
	s.Still(t.Context(), "m", frame(2))
	if v.count() != 1 || s.live["m"].still == nil {
		t.Fatal("a picture with the switch on was not kept and sent")
	}
}

func TestTurningItOffForgetsThePictureAndALateOneCannotReturn(t *testing.T) {
	t.Parallel()
	on := true
	s := service(&on)
	s.Still(t.Context(), "m", frame(1))
	turn := s.turns["m"]
	s.forget("m")
	if s.live["m"] != nil {
		t.Fatal("the picture outlived turning it off")
	}
	if s.turns["m"] == turn {
		t.Fatal("turning it off is not counted, so a picture in flight could land after it")
	}
	on = false
	s.Still(t.Context(), "m", frame(2))
	if s.live["m"] != nil {
		t.Fatal("a late picture was kept after turning it off")
	}
}

func TestAPictureOverTheSizeLimitIsDropped(t *testing.T) {
	t.Parallel()
	on := true
	s := service(&on)
	s.Still(t.Context(), "m", &pb.ScreenFrame{Jpeg: make([]byte, maxPicture+1)})
	if s.live["m"] != nil {
		t.Fatal("a picture over the limit was kept")
	}
	s.Still(t.Context(), "m", &pb.ScreenFrame{Jpeg: make([]byte, maxPicture)})
	if s.live["m"] == nil {
		t.Fatal("a picture at the limit was dropped")
	}
}

func TestAnAppReadsTheNewestAtOnceAndNothingAfterItLeaves(t *testing.T) {
	t.Parallel()
	on := true
	s := service(&on)
	s.Still(t.Context(), "m", frame(1))
	v := &viewer{id: "v"}
	s.Watch(t.Context(), v, "m", true)
	if v.count() != 1 || !v.got[0].GetScreenFrame().GetThumb() || v.got[0].GetScreenFrame().GetDesktop() != "snapshot:m" {
		t.Fatalf("the newest at once: %v", v.got)
	}
	s.Watch(t.Context(), v, "m", false)
	s.Still(t.Context(), "m", frame(2))
	s.Watch(t.Context(), v, "m", true)
	s.ViewerGone(v)
	s.Still(t.Context(), "m", frame(3))
	if v.count() != 2 {
		t.Fatalf("an app that stopped or left was sent %d pictures", v.count())
	}
}

func TestAComputerCannotPlantAPictureForAnother(t *testing.T) {
	t.Parallel()
	on := true
	s := service(&on)
	f := frame(1)
	f.Desktop = "snapshot:other"
	s.Still(t.Context(), "m", f)
	if s.live["other"] != nil || s.live["m"] == nil || s.live["m"].still.Desktop != "snapshot:m" {
		t.Fatalf("the picture went where its sender named: %v", s.live)
	}
}

func TestAnIdleOrOfflineComputerKeepsItsLastPicture(t *testing.T) {
	t.Parallel()
	on := true
	s := service(&on)
	s.Still(t.Context(), "m", frame(1))
	s.Report(t.Context(), "m", &pb.SnapshotReport{State: "on"})
	s.Gone(t.Context(), "m")
	if s.live["m"] == nil || s.live["m"].still == nil || s.live["m"].state != "" {
		t.Fatalf("what an offline computer keeps: %+v", s.live["m"])
	}
}

func TestRemovingAComputerForgetsItsPictureAndWatchers(t *testing.T) {
	t.Parallel()
	on := true
	s := service(&on)
	v := &viewer{id: "v"}
	s.Watch(t.Context(), v, "m", true)
	s.Still(t.Context(), "m", frame(1))
	s.Forget(t.Context(), "m")
	s.Still(t.Context(), "m", frame(2))
	if v.count() != 1 {
		t.Fatalf("a removed computer's watcher got %d pictures", v.count())
	}
}

func TestOnlyTheKnownReasonsReachTheRow(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"display": "display", "wayland": "wayland", "weird <b>": "platform", "": "platform"} {
		if got := reasonOr(in); got != want {
			t.Errorf("reasonOr(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMachineOfADesktopId(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"snapshot:abc": "abc", "snapshot:": "", "remote:abc": "", "abc": ""} {
		if m, ok := Machine(in); m != want || ok != (want != "") {
			t.Errorf("Machine(%q) = %q, %v", in, m, ok)
		}
	}
}
