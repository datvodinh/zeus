package desktops

import (
	"context"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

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

func TestInputRefusesWhenTheComputerIsGone(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	a := &fakeViewer{id: "a1"}
	r.s.driving["host:m9"], r.s.driving["host:gone"] = a, a
	wantCode(t, r.s.Input(context.Background(), a, &pb.ScreenInput{Desktop: "host:m9", Action: "click"}), "unavailable")
	wantCode(t, r.s.Input(context.Background(), a, &pb.ScreenInput{Desktop: "host:gone", Action: "click"}), "not_found")
}
