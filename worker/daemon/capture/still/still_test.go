package still

import (
	"bytes"
	"image/jpeg"
	"testing"
)

// halves is a BGRX picture, red on the left half and blue on the right, with padding after each row.
func halves(w, h, stride int) raw {
	pix := make([]byte, stride*h)
	for y := range h {
		for x := range w {
			p := pix[y*stride+x*4:]
			if x < w/2 {
				p[2] = 255
			} else {
				p[0] = 255
			}
		}
	}
	return raw{width: w, height: h, stride: stride, pix: pix}
}

func TestEncodeScalesDownAndKeepsColour(t *testing.T) {
	t.Parallel()
	s, err := encode(halves(3600, 2338, 3600*4+64))
	if err != nil {
		t.Fatal(err)
	}
	if s.Width != MaxWidth || s.Height != 831 {
		t.Fatalf("size %dx%d, want %dx831", s.Width, s.Height, MaxWidth)
	}
	img, err := jpeg.Decode(bytes.NewReader(s.JPEG))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != int(s.Width) || b.Dy() != int(s.Height) {
		t.Fatalf("JPEG is %v", b)
	}
	r, _, b, _ := img.At(100, 400).RGBA()
	r2, _, b2, _ := img.At(1180, 400).RGBA()
	if r>>8 < 200 || b>>8 > 60 || b2>>8 < 200 || r2>>8 > 60 {
		t.Fatalf("left %d,%d right %d,%d: colours swapped or lost", r>>8, b>>8, r2>>8, b2>>8)
	}
}

func TestEncodeKeepsASmallScreen(t *testing.T) {
	t.Parallel()
	s, err := encode(halves(800, 600, 3200))
	if err != nil || s.Width != 800 || s.Height != 600 {
		t.Fatalf("%dx%d, %v", s.Width, s.Height, err)
	}
}

func TestEncodeRefusesABadPicture(t *testing.T) {
	t.Parallel()
	for _, r := range []raw{{}, {width: 10, height: 10, stride: 39, pix: make([]byte, 390)}, {width: 10, height: 10, stride: 40, pix: make([]byte, 399)}} {
		if _, err := encode(r); err == nil {
			t.Errorf("encoded %dx%d stride %d of %d bytes", r.width, r.height, r.stride, len(r.pix))
		}
	}
}

func TestPixelsAreBlueFirstWhateverTheOrder(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		info uint32
		px   [4]byte
	}{
		"BGRA little, alpha first": {0x2000 | 2, [4]byte{1, 2, 3, 9}},
		"ABGR little, alpha last":  {0x2000 | 1, [4]byte{9, 1, 2, 3}},
		"ARGB big, alpha first":    {2, [4]byte{9, 3, 2, 1}},
		"RGBA big, alpha last":     {1, [4]byte{3, 2, 1, 9}},
	} {
		r := raw{width: 1, height: 1, stride: 4, pix: c.px[:]}
		toBlueFirst(r, c.info)
		if r.pix[0] != 1 || r.pix[1] != 2 || r.pix[2] != 3 {
			t.Errorf("%s: % x", name, r.pix)
		}
	}
}
