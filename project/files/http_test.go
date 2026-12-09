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

func TestShrinkKeepsASolidColour(t *testing.T) {
	t.Parallel()
	want := color.RGBA{R: 200, G: 100, B: 50, A: 255}
	out := shrink(solid(image.Rect(0, 0, 500, 300), want), 132)
	b := out.Bounds()
	for _, p := range []image.Point{b.Min, {b.Max.X - 1, b.Max.Y - 1}, {b.Dx() / 2, b.Dy() / 2}} {
		if got := color.RGBAModel.Convert(out.At(p.X, p.Y)); got != want {
			t.Errorf("pixel %v = %v, want %v", p, got, want)
		}
	}
}

func TestShrinkAveragesThePixelsItCovers(t *testing.T) {
	t.Parallel()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.White)
	img.Set(1, 1, color.White)
	img.Set(1, 0, color.RGBA{A: 255})
	img.Set(0, 1, color.RGBA{A: 255})
	got := color.RGBAModel.Convert(shrink(img, 1).At(0, 0)).(color.RGBA)
	if got.R != 127 || got.G != 127 || got.B != 127 || got.A != 255 {
		t.Errorf("a checkerboard shrinks to %v, want mid grey", got)
	}
}

func TestShrinkReadsFromTheImagesOwnOrigin(t *testing.T) {
	t.Parallel()
	want := color.RGBA{R: 10, G: 20, B: 30, A: 255}
	out := shrink(solid(image.Rect(50, 70, 450, 270), want), 100)
	b := out.Bounds()
	if b.Min != (image.Point{}) || b.Dx() != 100 || b.Dy() != 50 {
		t.Fatalf("bounds = %v", b)
	}
	if got := color.RGBAModel.Convert(out.At(99, 49)); got != want {
		t.Errorf("last pixel = %v, want %v", got, want)
	}
}
