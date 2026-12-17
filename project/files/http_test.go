package files

import (
	"image"
	"image/color"
	"testing"
)

func solid(r image.Rectangle, c color.Color) *image.RGBA {
	img := image.NewRGBA(r)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

func TestShrinkFitsTheSideAndKeepsTheShape(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name         string
		w, h, side   int
		wantW, wantH int
	}{
		{"landscape", 264, 132, 132, 132, 66},
		{"portrait", 100, 400, 132, 33, 132},
		{"square", 1000, 1000, 132, 132, 132},
		{"small images are not enlarged", 10, 20, 132, 10, 20},
		{"exactly the side", 132, 132, 132, 132, 132},
		{"a sliver keeps one pixel", 1000, 1, 132, 132, 1},
		{"a column keeps one pixel", 1, 1000, 132, 1, 132},
		{"one pixel", 1, 1, 132, 1, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			out := shrink(solid(image.Rect(0, 0, c.w, c.h), color.White), c.side)
			if b := out.Bounds(); b.Dx() != c.wantW || b.Dy() != c.wantH {
				t.Fatalf("shrink(%dx%d) = %dx%d, want %dx%d", c.w, c.h, b.Dx(), b.Dy(), c.wantW, c.wantH)
			}
		})
	}
}

func TestShrinkOfAnEmptyImageIsTheImage(t *testing.T) {
	t.Parallel()
	for _, r := range []image.Rectangle{image.Rect(0, 0, 0, 0), image.Rect(0, 0, 5, 0), image.Rect(0, 0, 0, 5)} {
		img := image.NewRGBA(r)
		if out := shrink(img, thumbSide); out != image.Image(img) {
			t.Errorf("shrink(%v) made a new image", r)
		}
	}
}
