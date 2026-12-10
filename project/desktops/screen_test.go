package desktops

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestWatchAsksTheDaemonForFrames(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	a := &fakeViewer{id: "a1"}
	if err := r.s.Watch(context.Background(), a, &pb.ScreenWatch{Run: "r1", On: true}); err != nil {
		t.Fatal(err)
	}
	w := r.link.lastWatch()
	if w == nil || !w.On || !w.Frames || w.Thumb || w.Desktop != "run:r1" || w.Run != "r1" {
		t.Errorf("the daemon was told %v", w)
	}
}

func TestWatchModes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name              string
		w                 *pb.ScreenWatch
		on, frames, thumb bool
	}{
		{"a full watch", &pb.ScreenWatch{Run: "r1", On: true}, true, true, false},
		{"frames asked for", &pb.ScreenWatch{Run: "r1", On: true, Frames: true}, true, true, false},
		{"a thumbnail only", &pb.ScreenWatch{Run: "r1", On: true, Thumb: true}, false, false, true},
		{"a thumbnail wins over frames", &pb.ScreenWatch{Run: "r1", On: true, Thumb: true, Frames: true}, false, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(Config{})
			if err := r.s.Watch(context.Background(), &fakeViewer{id: "a1"}, c.w); err != nil {
				t.Fatal(err)
			}
			w := r.link.lastWatch()
			if w.On != c.on || w.Frames != c.frames || w.Thumb != c.thumb {
				t.Errorf("the daemon was told on=%v frames=%v thumb=%v", w.On, w.Frames, w.Thumb)
			}
		})
	}
}

func TestWatchAddsUpWhatEveryViewerWants(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	ctx := context.Background()
	a, b := &fakeViewer{id: "a"}, &fakeViewer{id: "b"}
	watch := func(v *fakeViewer, on, thumb bool) {
		t.Helper()
		if err := r.s.Watch(ctx, v, &pb.ScreenWatch{Run: "r1", On: on, Thumb: thumb}); err != nil {
			t.Fatal(err)
		}
	}
	state := func() [3]bool {
		w := r.link.lastWatch()
		return [3]bool{w.On, w.Frames, w.Thumb}
	}
	watch(a, true, true)
	watch(b, true, false)
	if got := state(); got != [3]bool{true, true, true} {
		t.Errorf("a thumbnail and frames: on, frames, thumb = %v", got)
	}
	watch(b, false, false)
	if got := state(); got != [3]bool{false, false, true} {
		t.Errorf("only the thumbnail left: %v", got)
	}
	watch(a, false, false)
	if got := state(); got != [3]bool{false, false, false} {
		t.Errorf("no one left: %v", got)
	}
}

func TestWatchRefusesADesktopThatIsNotThere(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	for _, w := range []*pb.ScreenWatch{{Run: "nope", On: true}, {On: true}, {Desktop: "bogus", On: true}} {
		wantCode(t, r.s.Watch(context.Background(), &fakeViewer{id: "a1"}, w), "not_found")
	}
	if len(r.link.all()) != 0 || len(r.s.watchers) != 0 {
		t.Errorf("a refused watch was kept or sent")
	}
}

func TestUpdateWatchSaysNothingToAComputerThatIsOffline(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	r.h.addRun("far", "m9", "running")
	r.s.UpdateWatch(context.Background(), "run:far")
	r.s.UpdateWatch(context.Background(), "run:nope")
	if len(r.link.all()) != 0 {
		t.Errorf("pushed %v", r.link.all())
	}
}

func TestRelayFrameReachesTheViewersOfItsKind(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	ctx := context.Background()
	full, thumb, other := &fakeViewer{id: "full"}, &fakeViewer{id: "thumb"}, &fakeViewer{id: "other"}
	r.h.addRun("r2", "m1", "running")
	for _, w := range []struct {
		v *fakeViewer
		w *pb.ScreenWatch
	}{
		{full, &pb.ScreenWatch{Run: "r1", On: true}},
		{thumb, &pb.ScreenWatch{Run: "r1", On: true, Thumb: true}},
		{other, &pb.ScreenWatch{Run: "r2", On: true}},
	} {
		if err := r.s.Watch(ctx, w.v, w.w); err != nil {
			t.Fatal(err)
		}
	}
	r.s.RelayFrame(ctx, &pb.ScreenFrame{Run: "r1", Jpeg: []byte("F")})
	r.s.RelayFrame(ctx, &pb.ScreenFrame{Run: "r1", Jpeg: []byte("T"), Thumb: true})
	if got := full.got(); len(got) != 1 || string(got[0].Jpeg) != "F" {
		t.Errorf("the full viewer got %v", got)
	}
	if got := thumb.got(); len(got) != 1 || string(got[0].Jpeg) != "T" {
		t.Errorf("the thumbnail viewer got %v", got)
	}
	if got := other.got(); len(got) != 0 {
		t.Errorf("a viewer of another desktop got %v", got)
	}
	if len(r.h.covers) != 0 {
		t.Errorf("a frame was kept as a cover")
	}
}

func TestRelayFrameKeepsACoverAndShowsItToNoOne(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	ctx := context.Background()
	a := &fakeViewer{id: "a"}
	if err := r.s.Watch(ctx, a, &pb.ScreenWatch{Run: "r1", On: true}); err != nil {
		t.Fatal(err)
	}
	f := &pb.ScreenFrame{Run: "r1", Cover: true, Jpeg: []byte("C")}
	r.s.RelayFrame(ctx, f)
	if len(r.h.covers) != 1 || r.h.covers[0] != f {
		t.Errorf("covers = %v", r.h.covers)
	}
	if len(a.got()) != 0 {
		t.Errorf("a cover was relayed: %v", a.got())
	}
}

func TestRelayFrameOfTheRealScreenAlsoReachesThoseWatchingByRun(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	byRun, byDesk := &fakeViewer{id: "run"}, &fakeViewer{id: "desk"}
	r.s.watchers["run:r1"] = map[Viewer]watchMode{byRun: {}}
	r.s.watchers["host:m1"] = map[Viewer]watchMode{byDesk: {}}
	f := &pb.ScreenFrame{Desktop: "host:m1", Run: "r1", Jpeg: []byte("H")}
	r.s.RelayFrame(context.Background(), f)
	if got := byDesk.got(); len(got) != 1 || got[0].Desktop != "host:m1" {
		t.Errorf("the desktop's viewer got %v", got)
	}
	got := byRun.got()
	if len(got) != 1 || got[0].Desktop != "" || got[0].Run != "r1" || string(got[0].Jpeg) != "H" {
		t.Errorf("the run's viewer got %v, want the frame named by its run", got)
	}
	if f.Desktop != "host:m1" {
		t.Error("the frame itself was changed")
	}
}

func TestControlRefusedForAgentDesktops(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.auth.ok = true
	ctx := context.Background()
	a := &fakeViewer{id: "a1"}
	for _, c := range []*pb.ScreenControl{{Run: "r1", TakeOver: true}, {Desktop: "run:r1", TakeOver: true}, {Run: "r1"}, {Run: "r1", Background: true}} {
		if e := wireErr(t, r.s.Control(ctx, a, c), "forbidden"); e.Reason != "agent_desktop" {
			t.Errorf("Control(%v) reason = %q", c, e.Reason)
		}
	}
	for _, in := range []*pb.ScreenInput{{Run: "r1", Action: "click"}, {Desktop: "run:r1", Action: "key", Text: "a"}, {Desktop: "sandbox:m1", Action: "click"}} {
		if e := wireErr(t, r.s.Input(ctx, a, in), "forbidden"); e.Reason != "agent_desktop" {
			t.Errorf("Input(%v) reason = %q", in, e.Reason)
		}
	}
	if r.s.Driving("run:r1") || len(r.link.all()) != 0 || len(r.h.events) != 0 {
		t.Error("a refused control of an agent's desktop left a trace")
	}
}

func TestControlTakeOverAndHandBack(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.auth.ok = true
	r.lendHost()
	ctx := context.Background()
	a := &fakeViewer{id: "a1"}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Run: "r1", TakeOver: true}); err != nil {
		t.Fatal(err)
	}
	if !r.s.Driving("host:m1") {
		t.Fatal("you do not drive after taking over")
	}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Desktop: "host:m1", TakeOver: true}); err != nil {
		t.Fatal(err)
	}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Run: "r1"}); err != nil {
		t.Fatal(err)
	}
	if r.s.Driving("host:m1") {
		t.Fatal("you still drive after handing back")
	}
	if got, want := r.link.inputs(), []string{"take_over", "take_over", "hand_back"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the daemon was told %v, want %v", got, want)
	}
	if got, want := r.h.screens(), []string{"thread:t-r1 you", "thread:t-r1 you", "thread:t-r1 agent"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the thread was told %v, want %v", got, want)
	}
	// Taking over twice changes nothing the second time, so the fleet hears of it once.
	if got, want := r.h.desktopChanges(), []string{"driver host:m1 ready you", "driver host:m1 ready agent"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the fleet was told %v, want %v", got, want)
	}
}

func TestTakingOverTheRealScreenNeedsThePasskey(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.lendHost()
	if e := wireErr(t, r.s.Control(context.Background(), &fakeViewer{id: "a1"}, &pb.ScreenControl{Desktop: "host:m1", TakeOver: true}), "forbidden"); e.Reason != "passkey" {
		t.Errorf("reason = %q", e.Reason)
	}
	if r.s.Driving("host:m1") || len(r.link.all()) != 0 {
		t.Error("a take-over without the passkey left a trace")
	}
}

func TestControlRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.auth.ok = true
	a := &fakeViewer{id: "a1"}
	wantCode(t, r.s.Control(context.Background(), a, &pb.ScreenControl{Run: "nope", TakeOver: true}), "not_found")
	wantCode(t, r.s.Control(context.Background(), a, &pb.ScreenControl{TakeOver: true}), "not_found")
	wantCode(t, r.s.Control(context.Background(), a, &pb.ScreenControl{Desktop: "host:gone", TakeOver: true}), "not_found")
	wantCode(t, r.s.Control(context.Background(), a, &pb.ScreenControl{Desktop: "host:m9", TakeOver: true}), "unavailable")
	if r.s.Driving("host:m9") || len(r.link.all()) != 0 || len(r.h.events) != 0 {
		t.Error("a refused take-over left a trace")
	}
}

func TestControlPassesOnAFailedPush(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.auth.ok = true
	r.link.err = errors.New("socket closed")
	if err := r.s.Control(context.Background(), &fakeViewer{id: "a1"}, &pb.ScreenControl{Desktop: "host:m1", TakeOver: true}); !errors.Is(err, r.link.err) {
		t.Errorf("err = %v", err)
	}
}

func TestBackgroundHandsBackAfterTheWait(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: 5 * time.Millisecond})
	r.auth.ok = true
	r.lendHost()
	ctx := context.Background()
	a := &fakeViewer{id: "a1"}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Desktop: "host:m1", TakeOver: true}); err != nil {
		t.Fatal(err)
	}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Desktop: "host:m1", Background: true}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the hand-back", func() bool { return len(r.link.inputs()) == 2 })
	if got := r.link.inputs(); got[1] != "hand_back" {
		t.Errorf("the daemon was told %v", got)
	}
	if r.s.Driving("host:m1") {
		t.Error("you still drive after the wait")
	}
	if got := r.h.desktopChanges(); got[len(got)-1] != "timeout host:m1 ready agent" {
		t.Errorf("the fleet was told %v", got)
	}
}

func TestBackgroundDoesNothingWhenYouDoNotDrive(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	if err := r.s.Control(context.Background(), &fakeViewer{id: "a1"}, &pb.ScreenControl{Desktop: "host:m1", Background: true}); err != nil {
		t.Fatal(err)
	}
	if len(r.s.handBack) != 0 || len(r.link.all()) != 0 {
		t.Errorf("hand-backs = %d, pushed %v", len(r.s.handBack), r.link.all())
	}
}

func TestTakingOverAgainCancelsThePendingHandBack(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.auth.ok = true
	ctx := context.Background()
	a := &fakeViewer{id: "a1"}
	for _, c := range []*pb.ScreenControl{{Desktop: "host:m1", TakeOver: true}, {Desktop: "host:m1", Background: true}} {
		if err := r.s.Control(ctx, a, c); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.s.handBack) != 1 {
		t.Fatalf("hand-backs = %d, want 1 pending", len(r.s.handBack))
	}
	r.s.StartHandBack("host:m1")
	if len(r.s.handBack) != 1 {
		t.Errorf("a second hand-back was started")
	}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Desktop: "host:m1", TakeOver: true}); err != nil {
		t.Fatal(err)
	}
	if len(r.s.handBack) != 0 || !r.s.Driving("host:m1") {
		t.Errorf("hand-backs = %d, driving = %v", len(r.s.handBack), r.s.Driving("host:m1"))
	}
}

func TestInputNeedsYouToDrive(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.auth.ok = true
	r.lendHost()
	ctx := context.Background()
	a := &fakeViewer{id: "a1"}
	wantCode(t, r.s.Input(ctx, a, &pb.ScreenInput{Desktop: "host:m1", Action: "click"}), "conflict")
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Desktop: "host:m1", TakeOver: true}); err != nil {
		t.Fatal(err)
	}
	if err := r.s.Input(ctx, a, &pb.ScreenInput{Run: "r1", Action: "click", X: 3, Y: 4}); err != nil {
		t.Fatal(err)
	}
	evs := r.link.all()
	in := evs[len(evs)-1].GetScreenInput()
	if in.GetAction() != "click" || in.Desktop != "host:m1" || in.Run != "r1" || in.X != 3 || in.Y != 4 {
		t.Errorf("the daemon got %v", in)
	}
}

func TestInputRefusesWhenTheComputerIsGone(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	a := &fakeViewer{id: "a1"}
	r.s.driving["host:m9"], r.s.driving["host:gone"] = a, a
	wantCode(t, r.s.Input(context.Background(), a, &pb.ScreenInput{Desktop: "host:m9", Action: "click"}), "unavailable")
	wantCode(t, r.s.Input(context.Background(), a, &pb.ScreenInput{Desktop: "host:gone", Action: "click"}), "not_found")
}
