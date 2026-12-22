package still

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"os/exec"
	"testing"
	"time"
)

// A real X server, when Xvfb is installed: the root window is black, so the still is a black picture of its size.
func TestTakeReadsAnXServer(t *testing.T) {
	path, err := exec.LookPath("Xvfb")
	if err != nil {
		t.Skip("no Xvfb")
	}
	display := fmt.Sprintf(":%d", 90+time.Now().UnixNano()%100)
	cmd := exec.CommandContext(t.Context(), path, display, "-screen", "0", "1600x900x24", "-nolisten", "tcp", "-noreset")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Wait() })
	var s struct {
		w, h uint32
		jpg  []byte
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		got, err := Take(display)
		if err == nil {
			s.w, s.h, s.jpg = got.Width, got.Height, got.JPEG
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if s.w != 1280 || s.h != 720 {
		t.Fatalf("%dx%d, want 1280x720", s.w, s.h)
	}
	if _, err := jpeg.Decode(bytes.NewReader(s.jpg)); err != nil {
		t.Fatal(err)
	}
}
