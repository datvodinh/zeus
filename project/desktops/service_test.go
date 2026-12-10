package desktops

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestViewerGoneForgetsWhatItWatchedAndSaysWhatItDrove(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	a, b := &fakeViewer{id: "a"}, &fakeViewer{id: "b"}
	r.s.watchers["run:r1"] = map[Viewer]watchMode{a: {}, b: {}}
	r.s.watchers["run:r2"] = map[Viewer]watchMode{a: {thumb: true}}
	r.s.watchers["host:m1"] = map[Viewer]watchMode{b: {}}
	r.s.driving["host:m1"], r.s.driving["host:m2"] = a, b
	watched, drove := r.s.ViewerGone(a)
	slices.Sort(watched)
	if !slices.Equal(watched, []string{"run:r1", "run:r2"}) || !slices.Equal(drove, []string{"host:m1"}) {
		t.Errorf("watched, drove = %v, %v", watched, drove)
	}
	if _, ok := r.s.watchers["run:r1"][a]; ok {
		t.Error("the gone app still watches")
	}
	if _, ok := r.s.watchers["run:r1"][b]; !ok {
		t.Error("another app's watch was dropped")
	}
	// What it drove stays driven: the caller starts the hand-back.
	if !r.s.Driving("host:m1") {
		t.Error("the real screen was handed back at once")
	}
	watched, drove = r.s.ViewerGone(&fakeViewer{id: "c"})
	if watched != nil || drove != nil {
		t.Errorf("an app that did nothing: %v, %v", watched, drove)
	}
}

func TestDrivingIsFalseUntilYouTakeOver(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	if r.s.Driving("host:m1") {
		t.Error("driving before any take-over")
	}
	r.s.driving["host:m1"] = &fakeViewer{id: "a"}
	if !r.s.Driving("host:m1") || r.s.Driving("host:m2") {
		t.Error("Driving does not follow the take-over")
	}
}

func TestHostSwitchedScreenOffHandsBackAndCloses(t *testing.T) {
	t.Parallel()
	r := newRig(Config{HandBack: time.Hour})
	r.s.driving["host:m1"] = &fakeViewer{id: "a"}
	r.s.StartHandBack("host:m1")
	r.s.HostSwitched(context.Background(), "m1", true, true)
	if r.s.Driving("host:m1") || len(r.s.handBack) != 0 {
		t.Error("the real screen is still driven after it was switched off")
	}
	evs := r.link.all()
	if len(evs) != 1 || evs[0].GetDesktopClose().GetDesktop() != "host:m1" {
		t.Errorf("the daemon was told %v, want only to close the screen", evs)
	}
}

func TestHostSwitchedAgentsOffTakesTheScreenFromTheAgent(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	r.s.driving["host:m1"] = &fakeViewer{id: "a"}
	r.s.HostSwitched(context.Background(), "m1", false, true)
	evs := r.link.all()
	if len(evs) != 1 {
		t.Fatalf("pushed %v", evs)
	}
	if in := evs[0].GetScreenInput(); in.GetAction() != "release" || in.GetDesktop() != "host:m1" {
		t.Errorf("the daemon was told %v", evs[0])
	}
	if !r.s.Driving("host:m1") {
		t.Error("your own take-over was dropped when only agents were switched off")
	}
}

func TestHostSwitchedSaysNothingWhenNothingWentOffOrTheComputerIsOffline(t *testing.T) {
	t.Parallel()
	r := newRig(Config{})
	ctx := context.Background()
	r.s.HostSwitched(ctx, "m1", false, false)
	r.s.driving["host:m9"] = &fakeViewer{id: "a"}
	r.s.HostSwitched(ctx, "m9", true, false)
	r.s.HostSwitched(ctx, "m9", false, true)
	if len(r.link.all()) != 0 {
		t.Errorf("pushed %v", r.link.all())
	}
	if r.s.Driving("host:m9") {
		t.Error("an offline computer's screen stays driven after it was switched off")
	}
}

func TestBadIsABadRequest(t *testing.T) {
	t.Parallel()
	we := wireErr(t, bad("kind is %s or %s", "sandbox", "host"), "bad_request")
	if we.Message != "kind is sandbox or host" {
		t.Errorf("message = %q", we.Message)
	}
}
