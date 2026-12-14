package input

import (
	"log/slog"
	"math"
	"os"
	"testing"
	"time"

	"github.com/ebitengine/purego"

	"example.com/app/shared/media"
)

// TestLivePointerLands moves the real pointer and presses Left Shift, and reads both back. It needs the Accessibility grant and moves the
// mouse of whoever is at the Mac, so it runs only with INPUT_LIVE=1.
func TestLivePointerLands(t *testing.T) {
	if os.Getenv("INPUT_LIVE") == "" {
		t.Skip("set INPUT_LIVE=1 to move the real pointer")
	}
	j, err := New("", slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	var create func(uintptr) uintptr
	var keyState func(int32, uint16) bool
	var location func(uintptr) cgPoint
	g, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW)
	if err != nil {
		t.Fatal(err)
	}
	purego.RegisterLibFunc(&create, g, "CGEventCreate")
	purego.RegisterLibFunc(&location, g, "CGEventGetLocation")
	purego.RegisterLibFunc(&keyState, g, "CGEventSourceKeyState")
	b := j.b.(*darwin).bounds
	for _, p := range [][2]uint16{{0, 0}, {65535, 65535}, {16384, 49152}} {
		j.Apply(media.Input{Op: media.InputMove, X: p[0], Y: p[1]})
		time.Sleep(30 * time.Millisecond)
		ev := create(0)
		at := location(ev)
		cg.release(ev)
		wx := b.Origin.X + float64(p[0])/65535*(b.Size.X-1)
		wy := b.Origin.Y + float64(p[1])/65535*(b.Size.Y-1)
		if math.Abs(at.X-wx) > 1 || math.Abs(at.Y-wy) > 1 {
			t.Errorf("moved to %v: pointer at %.0f,%.0f, want %.0f,%.0f", p, at.X, at.Y, wx, wy)
		}
	}
	shift := codes[usageLeftShift].Mac
	j.Apply(media.Input{Op: media.InputKeyDown, Key: usageLeftShift})
	time.Sleep(30 * time.Millisecond)
	down := keyState(hidSystemState, shift)
	j.Apply(media.Input{Op: media.InputReleaseAll})
	time.Sleep(30 * time.Millisecond)
	if !down || keyState(hidSystemState, shift) {
		t.Errorf("Left Shift: down %v, still down after release %v", down, keyState(hidSystemState, shift))
	}
}
