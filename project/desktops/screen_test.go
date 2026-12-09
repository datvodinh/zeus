package desktops

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestWatchWithoutLiveKitAsksTheDaemonForFrames(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	a := &fakeViewer{id: "a1"}
	resp, err := r.s.Watch(context.Background(), a, &pb.ScreenWatch{Run: "r1", On: true})
	if err != nil || resp != nil {
		t.Fatalf("Watch = %v, %v", resp, err)
	}
	w := r.link.lastWatch()
	if w == nil || !w.On || !w.Frames || w.Thumb || w.Desktop != "run:r1" || w.Run != "r1" || w.LivekitToken != "" {
		t.Errorf("the daemon was told %v", w)
	}
}

func TestWatchWithLiveKitAnswersARoomToken(t *testing.T) {
	t.Parallel()
	r := newRig(liveKitCfg)
	a := &fakeViewer{id: "a1"}
	resp, err := r.s.Watch(context.Background(), a, &pb.ScreenWatch{Run: "r1", On: true})
	if err != nil {
		t.Fatal(err)
	}
	live := resp.GetScreenLive()
	if live.GetUrl() != "wss://live.example.com" || live.GetRoom() != "screen-r1" {
		t.Fatalf("answer = %v", resp)
	}
	claims, err := parse(t, live.Token, "secret1")
	if err != nil || claims["sub"] != "viewer-a1" {
		t.Errorf("viewer token: %v, %v", claims, err)
	}
	w := r.link.lastWatch()
	if !w.On || w.Frames || w.LivekitUrl != "wss://live.example.com" {
		t.Fatalf("the daemon was told %v", w)
	}
	claims, err = parse(t, w.LivekitToken, "secret1")
	if err != nil || claims["sub"] != "computer-m1" {
		t.Errorf("computer token: %v, %v", claims, err)
	}
}

func TestWatchModesWithLiveKit(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name              string
		w                 *pb.ScreenWatch
		on, frames, thumb bool
	}{
		{"frames asked for", &pb.ScreenWatch{Run: "r1", On: true, Frames: true}, true, true, false},
		{"a thumbnail only", &pb.ScreenWatch{Run: "r1", On: true, Thumb: true}, false, false, true},
		{"a thumbnail wins over frames", &pb.ScreenWatch{Run: "r1", On: true, Thumb: true, Frames: true}, false, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(liveKitCfg)
			resp, err := r.s.Watch(context.Background(), &fakeViewer{id: "a1"}, c.w)
			if err != nil || resp != nil {
				t.Fatalf("Watch = %v, %v: want no room token", resp, err)
			}
			w := r.link.lastWatch()
			if w.On != c.on || w.Frames != c.frames || w.Thumb != c.thumb {
				t.Errorf("the daemon was told on=%v frames=%v thumb=%v", w.On, w.Frames, w.Thumb)
			}
			if !c.on && w.LivekitToken != "" {
				t.Error("the daemon got a publish token with no one watching the track")
			}
		})
	}
}

func TestWatchAddsUpWhatEveryViewerWants(t *testing.T) {
	t.Parallel()
	r := newRig(liveKitCfg)
	ctx := context.Background()
	a, b, c := &fakeViewer{id: "a"}, &fakeViewer{id: "b"}, &fakeViewer{id: "c"}
	watch := func(v *fakeViewer, on, frames, thumb bool) {
		t.Helper()
		if _, err := r.s.Watch(ctx, v, &pb.ScreenWatch{Run: "r1", On: on, Frames: frames, Thumb: thumb}); err != nil {
			t.Fatal(err)
		}
	}
	state := func() [3]bool {
		w := r.link.lastWatch()
		return [3]bool{w.On, w.Frames, w.Thumb}
	}
	watch(a, true, false, true)
	watch(b, true, false, false)
	if got := state(); got != [3]bool{true, false, true} {
		t.Errorf("a thumbnail and a track: on, frames, thumb = %v", got)
	}
	watch(c, true, true, false)
	if got := state(); got != [3]bool{true, true, true} {
		t.Errorf("plus frames: %v", got)
	}
	watch(c, false, false, false)
	watch(b, false, false, false)
	if got := state(); got != [3]bool{false, false, true} {
		t.Errorf("only the thumbnail left: %v", got)
	}
	watch(a, false, false, false)
	if got := state(); got != [3]bool{false, false, false} {
		t.Errorf("no one left: %v", got)
	}
}

func TestWatchRefusesADesktopThatIsNotThere(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	for _, w := range []*pb.ScreenWatch{{Run: "nope", On: true}, {On: true}, {Desktop: "bogus", On: true}} {
		_, err := r.s.Watch(context.Background(), &fakeViewer{id: "a1"}, w)
		wantCode(t, err, "not_found")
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
		if _, err := r.s.Watch(ctx, w.v, w.w); err != nil {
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
	if _, err := r.s.Watch(ctx, a, &pb.ScreenWatch{Run: "r1", On: true}); err != nil {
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
	r.s.watchers["run:r1"] = map[Viewer]watchMode{byRun: {frames: true}}
	r.s.watchers["host:m1"] = map[Viewer]watchMode{byDesk: {frames: true}}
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

func TestControlTakeOverAndHandBack(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	ctx := context.Background()
	a := &fakeViewer{id: "a1"}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Run: "r1", TakeOver: true}); err != nil {
		t.Fatal(err)
	}
	if !r.s.Driving("run:r1") {
		t.Fatal("you do not drive after taking over")
	}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Run: "r1", TakeOver: true}); err != nil {
		t.Fatal(err)
	}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Run: "r1"}); err != nil {
		t.Fatal(err)
	}
	if r.s.Driving("run:r1") {
		t.Fatal("you still drive after handing back")
	}
	if got, want := r.link.inputs(), []string{"take_over", "take_over", "hand_back"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the daemon was told %v, want %v", got, want)
	}
	if got, want := r.h.screens(), []string{"thread:t-r1 you", "thread:t-r1 you", "thread:t-r1 agent"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the thread was told %v, want %v", got, want)
	}
	// Taking over twice changes nothing the second time, so the fleet hears of it once.
	if got, want := r.h.desktopChanges(), []string{"driver run:r1 off you", "driver run:r1 off none"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the fleet was told %v, want %v", got, want)
	}
}

func TestControlRefusals(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.h.addRun("far", "m9", "running")
	a := &fakeViewer{id: "a1"}
	wantCode(t, r.s.Control(context.Background(), a, &pb.ScreenControl{Run: "nope", TakeOver: true}), "not_found")
	wantCode(t, r.s.Control(context.Background(), a, &pb.ScreenControl{TakeOver: true}), "not_found")
	wantCode(t, r.s.Control(context.Background(), a, &pb.ScreenControl{Run: "far", TakeOver: true}), "unavailable")
	if r.s.Driving("run:far") || len(r.link.all()) != 0 || len(r.h.events) != 0 {
		t.Error("a refused take-over left a trace")
	}
}

func TestControlPassesOnAFailedPush(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.link.err = errors.New("socket closed")
	if err := r.s.Control(context.Background(), &fakeViewer{id: "a1"}, &pb.ScreenControl{Run: "r1", TakeOver: true}); !errors.Is(err, r.link.err) {
		t.Errorf("err = %v", err)
	}
}

func TestBackgroundHandsBackAfterTheWait(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: 5 * time.Millisecond})
	ctx := context.Background()
	a := &fakeViewer{id: "a1"}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Run: "r1", TakeOver: true}); err != nil {
		t.Fatal(err)
	}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Run: "r1", Background: true}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the hand-back", func() bool { return len(r.link.inputs()) == 2 })
	if got := r.link.inputs(); got[1] != "hand_back" {
		t.Errorf("the daemon was told %v", got)
	}
	if r.s.Driving("run:r1") {
		t.Error("you still drive after the wait")
	}
	if got := r.h.desktopChanges(); got[len(got)-1] != "timeout run:r1 off none" {
		t.Errorf("the fleet was told %v", got)
	}
}

func TestBackgroundDoesNothingWhenYouDoNotDrive(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	if err := r.s.Control(context.Background(), &fakeViewer{id: "a1"}, &pb.ScreenControl{Run: "r1", Background: true}); err != nil {
		t.Fatal(err)
	}
	if len(r.s.handBack) != 0 || len(r.link.all()) != 0 {
		t.Errorf("hand-backs = %d, pushed %v", len(r.s.handBack), r.link.all())
	}
}

func TestTakingOverAgainCancelsThePendingHandBack(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	ctx := context.Background()
	a := &fakeViewer{id: "a1"}
	for _, c := range []*pb.ScreenControl{{Run: "r1", TakeOver: true}, {Run: "r1", Background: true}} {
		if err := r.s.Control(ctx, a, c); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.s.handBack) != 1 {
		t.Fatalf("hand-backs = %d, want 1 pending", len(r.s.handBack))
	}
	r.s.StartHandBack("run:r1")
	if len(r.s.handBack) != 1 {
		t.Errorf("a second hand-back was started")
	}
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Run: "r1", TakeOver: true}); err != nil {
		t.Fatal(err)
	}
	if len(r.s.handBack) != 0 || !r.s.Driving("run:r1") {
		t.Errorf("hand-backs = %d, driving = %v", len(r.s.handBack), r.s.Driving("run:r1"))
	}
}

func TestInputNeedsYouToDrive(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	ctx := context.Background()
	a := &fakeViewer{id: "a1"}
	wantCode(t, r.s.Input(ctx, a, &pb.ScreenInput{Run: "r1", Action: "click"}), "conflict")
	if err := r.s.Control(ctx, a, &pb.ScreenControl{Run: "r1", TakeOver: true}); err != nil {
		t.Fatal(err)
	}
	if err := r.s.Input(ctx, a, &pb.ScreenInput{Run: "r1", Action: "click", X: 3, Y: 4}); err != nil {
		t.Fatal(err)
	}
	evs := r.link.all()
	in := evs[len(evs)-1].GetScreenInput()
	if in.GetAction() != "click" || in.Desktop != "run:r1" || in.Run != "r1" || in.X != 3 || in.Y != 4 {
		t.Errorf("the daemon got %v", in)
	}
}

func TestInputRefusesWhenTheComputerOrRunIsGone(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.h.addRun("far", "m9", "running")
	a := &fakeViewer{id: "a1"}
	r.s.driving["run:far"], r.s.driving["run:gone"] = a, a
	wantCode(t, r.s.Input(context.Background(), a, &pb.ScreenInput{Run: "far", Action: "click"}), "unavailable")
	wantCode(t, r.s.Input(context.Background(), a, &pb.ScreenInput{Run: "gone", Action: "click"}), "not_found")
}
