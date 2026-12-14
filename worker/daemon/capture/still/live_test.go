//go:build darwin || windows

package still

import (
	"bytes"
	"image/jpeg"
	"os"
	"testing"
	"time"
)

// TestLiveStill takes a still of the real display; STILL_DISPLAY names it. It reads the screen of whoever is at the
// computer, so it runs only with STILL_LIVE=1, and keeps the picture in memory.
func TestLiveStill(t *testing.T) {
	if os.Getenv("STILL_LIVE") == "" {
		t.Skip("set STILL_LIVE=1 to take a still of the real display")
	}
	start := time.Now()
	s, err := Take(os.Getenv("STILL_DISPLAY"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(s.JPEG))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[uint32]bool{}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 37 {
		for x := b.Min.X; x < b.Max.X; x += 37 {
			r, g, bl, _ := img.At(x, y).RGBA()
			seen[r>>12<<8|g>>12<<4|bl>>12] = true
		}
	}
	t.Logf("%dx%d, %d KB, %d colours sampled, %v", s.Width, s.Height, len(s.JPEG)>>10, len(seen), time.Since(start))
	if s.Width > MaxWidth || len(seen) < 4 {
		t.Fatalf("a %dx%d still with %d colours is not a screen", s.Width, s.Height, len(seen))
	}
}
