package input

import (
	"log/slog"
	"os"
	"testing"
	"time"
	"unsafe"

	"example.com/app/shared/media"
)

// TestLivePointerLands moves the real pointer and presses Left Shift, and reads both back. It moves the mouse of
// whoever is at the computer, so it runs only with INPUT_LIVE=1; INPUT_DISPLAY names the display.
func TestLivePointerLands(t *testing.T) {
	if os.Getenv("INPUT_LIVE") == "" {
		t.Skip("set INPUT_LIVE=1 to move the real pointer")
	}
	j, err := New(os.Getenv("INPUT_DISPLAY"), slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	cursor := user32.NewProc("GetCursorPos")
	keyState := user32.NewProc("GetAsyncKeyState")
	d := j.b.(*win).display
	for _, p := range [][2]uint16{{0, 0}, {65535, 65535}, {16384, 49152}} {
		j.Apply(media.Input{Op: media.InputMove, X: p[0], Y: p[1]})
		time.Sleep(30 * time.Millisecond)
		var at struct{ x, y int32 }
		_, _, _ = cursor.Call(uintptr(unsafe.Pointer(&at)))
		wx := d.left + int32(float64(p[0])/65535*float64(d.right-d.left-1)+0.5)
		wy := d.top + int32(float64(p[1])/65535*float64(d.bottom-d.top-1)+0.5)
		if abs(at.x-wx) > 1 || abs(at.y-wy) > 1 {
			t.Errorf("moved to %v: pointer at %d,%d, want %d,%d", p, at.x, at.y, wx, wy)
		}
	}
	const vkLShift = 0xA0
	shiftDown := func() bool { v, _, _ := keyState.Call(vkLShift); return v&0x8000 != 0 }
	j.Apply(media.Input{Op: media.InputKeyDown, Key: usageLeftShift})
	time.Sleep(30 * time.Millisecond)
	down := shiftDown()
	j.Apply(media.Input{Op: media.InputReleaseAll})
	time.Sleep(30 * time.Millisecond)
	if !down || shiftDown() {
		t.Errorf("Left Shift: down %v, still down after release %v", down, shiftDown())
	}
}

func abs(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}
