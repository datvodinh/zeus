package desktops

import (
	"slices"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func act(action string) *pb.ScreenInput { return &pb.ScreenInput{Action: action} }

func TestKeyNameMapsTheAppsKeyNamesToTheSandboxes(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"esc": "escape", "Esc": "escape", "option": "alt", "CMD": "super", "pageup": "pageup", "enter": "enter", "a": "a", "A": "A", "": "",
	} {
		if got := keyName(in); got != want {
			t.Errorf("keyName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTakingOverAndHandingBackNeedNoSidecar(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	k := w.set.Get("sandbox:mac_1", "")
	k.Input(act("take_over"))
	if !k.IsDriving() {
		t.Fatal("take_over did not make the person the driver")
	}
	k.Input(act("hand_back"))
	if k.IsDriving() {
		t.Fatal("hand_back left the person driving")
	}
	if len(w.calls()) != 0 || len(w.reports("sandbox:mac_1")) != 0 {
		t.Fatalf("taking over booted the desktop: %v", w.calls())
	}
}

func TestInputEventsReachTheSidecarAsItsCalls(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	k := w.set.Get("sandbox:mac_1", "")
	inputs := []*pb.ScreenInput{
		{Action: "click", X: 10, Y: 20},
		{Action: "click", X: 1, Y: 2, Button: "right"},
		{Action: "double", X: 3, Y: 4, Button: "right"},
		{Action: "move", X: 5, Y: 6},
		{Action: "drag", X: 1, Y: 2, ToX: 30, ToY: 40},
		{Action: "type", Text: "hello \"you\""},
		{Action: "paste", Text: "pasted"},
		{Action: "key", Text: "esc"},
		{Action: "key", Text: "s", Mods: []string{"cmd", "option", "shift"}},
		{Action: "scroll", X: 7, Y: 8, Dy: -3},
		{Action: "wiggle", X: 1},
	}
	for _, in := range inputs {
		k.Input(in)
	}
	want := []string{
		`click {"button":"left","x":10,"y":20}`,
		`click {"button":"right","x":1,"y":2}`,
		`click {"button":"double","x":3,"y":4}`,
		`move {"x":5,"y":6}`,
		`drag {"button":"left","to_x":30,"to_y":40,"x":1,"y":2}`,
		`type {"text":"hello \"you\""}`,
		`paste {"text":"pasted"}`,
		`key {"keys":"escape"}`,
		`key {"keys":"super+alt+shift+s"}`,
		`scroll {"dy":-3,"x":7,"y":8}`,
	}
	var got []string
	for _, c := range w.calls() {
		if !strings.HasPrefix(c, "argv ") && !strings.HasPrefix(c, "start ") {
			got = append(got, c)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the sidecar was asked\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestInputOnADesktopThatCannotBootIsDropped(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "none")
	w.set.Get("sandbox:mac_1", "").Input(&pb.ScreenInput{Action: "click", X: 1, Y: 1})
}

func TestAWatchedDesktopSendsNumberedFramesAndThumbnails(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	k := w.set.Get("sandbox:mac_1", "")
	k.SetWatch(&pb.ScreenWatch{On: true, Frames: true, Thumb: true})
	if _, err := k.Client(deadline(t)); err != nil {
		t.Fatal(err)
	}
	eventually(t, "two frames and a thumbnail", func() bool {
		var frames, thumbs int
		for _, f := range w.frames() {
			if f.GetThumb() {
				thumbs++
			} else {
				frames++
			}
		}
		return frames >= 2 && thumbs >= 1
	})
	next := uint64(1)
	for _, f := range w.frames() {
		if f.GetDesktop() != "sandbox:mac_1" || string(f.GetJpeg()) != "jpg" || f.GetCover() || f.GetRun() != "" {
			t.Fatalf("frame = %v", f)
		}
		if f.GetThumb() {
			if f.GetWidth() != 320 || f.GetFrame() != 0 {
				t.Fatalf("thumbnail = %v, want 320 wide and unnumbered", f)
			}
			continue
		}
		if f.GetFrame() != next || f.GetWidth() != 1280 {
			t.Fatalf("frame %d is numbered %d and %d wide", next, f.GetFrame(), f.GetWidth())
		}
		next++
	}
}

func TestAnAgentsDesktopSendsACoverStillWithoutAnyoneWatching(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	k := w.set.Get("run:r1", "r1")
	if _, err := k.Client(deadline(t)); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the cover still", func() bool { return len(w.frames()) >= 1 })
	f := w.frames()[0]
	if !f.GetCover() || f.GetRun() != "r1" || f.GetWidth() != 640 || f.GetThumb() || f.GetFrame() != 0 {
		t.Fatalf("cover = %v", f)
	}
}

func publishes(w *world) (pub, unpub int) {
	for _, c := range w.calls() {
		if strings.HasPrefix(c, "publish ") {
			pub++
		}
		if strings.HasPrefix(c, "unpublish ") {
			unpub++
		}
	}
	return pub, unpub
}

func TestAWatchWithARoomTokenPublishesVideoInPlaceOfFrames(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	k := w.set.Get("sandbox:mac_1", "")
	k.SetWatch(&pb.ScreenWatch{On: true, LivekitUrl: "wss://live.example", LivekitToken: "room-token"})
	if _, err := k.Client(deadline(t)); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the publish call", func() bool { pub, _ := publishes(w); return pub == 1 })
	var call string
	for _, c := range w.calls() {
		if strings.HasPrefix(c, "publish ") {
			call = c
		}
	}
	if call != `publish {"fps":10,"max_width":1280,"token":"room-token","url":"wss://live.example"}` {
		t.Fatalf("the sidecar was asked %s", call)
	}
	k.SetWatch(&pb.ScreenWatch{})
	eventually(t, "the unpublish call", func() bool { _, unpub := publishes(w); return unpub == 1 })
	if pub, _ := publishes(w); pub != 1 {
		t.Fatalf("published %d times for one watch", pub)
	}
	if n := len(w.frames()); n != 0 {
		t.Fatalf("%d frames went over the socket beside the video track", n)
	}
}

func TestAWatchFallsBackToFramesWhenPublishingFails(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "nopublish")
	k := w.set.Get("sandbox:mac_1", "")
	k.SetWatch(&pb.ScreenWatch{On: true, LivekitUrl: "wss://live.example", LivekitToken: "room-token"})
	if _, err := k.Client(deadline(t)); err != nil {
		t.Fatal(err)
	}
	eventually(t, "frames after the failed publish", func() bool { return len(w.frames()) >= 2 })
	if pub, _ := publishes(w); pub != 1 {
		t.Fatalf("publishing was tried %d times in one watch", pub)
	}
}
