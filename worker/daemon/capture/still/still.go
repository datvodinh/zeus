// Package still takes the remote desktop's still: one picture of the display with the platform's own screenshot
// call, scaled down and made a JPEG. It is held in memory only; nothing is written to disk.
package still

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"

	"example.com/app/shared/media"
)

const (
	// MaxWidth and quality match an agent desktop's cover.
	MaxWidth = 1280
	quality  = 70
)

// raw is a screenshot in 32-bit pixels, blue first (BGRX or BGRA), stride bytes a row.
type raw struct {
	width, height, stride int
	pix                   []byte
}

// Take takes a still of display, in the fork's name for it; empty is the main display.
func Take(display string) (media.Still, error) {
	r, err := grab(display)
	if err != nil {
		return media.Still{}, err
	}
	return encode(r)
}

var errPicture = errors.New("still: the screenshot is not a 32-bit picture")

// encode scales r to MaxWidth by averaging each output pixel's source area, then encodes it.
func encode(r raw) (media.Still, error) {
	if r.width <= 0 || r.height <= 0 || r.stride < r.width*4 || len(r.pix) < r.stride*(r.height-1)+r.width*4 {
		return media.Still{}, errPicture
	}
	w, h := r.width, r.height
	if w > MaxWidth {
		w, h = MaxWidth, max(1, r.height*MaxWidth/r.width)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		y0, y1 := y*r.height/h, max((y+1)*r.height/h, y*r.height/h+1)
		for x := range w {
			x0, x1 := x*r.width/w, max((x+1)*r.width/w, x*r.width/w+1)
			var sb, sg, sr, n int
			for sy := y0; sy < y1; sy++ {
				row := r.pix[sy*r.stride:]
				for sx := x0; sx < x1; sx++ {
					p := row[sx*4:]
					sb, sg, sr, n = sb+int(p[0]), sg+int(p[1]), sr+int(p[2]), n+1
				}
			}
			o := img.Pix[y*img.Stride+x*4:]
			o[0], o[1], o[2], o[3] = byte(sr/n), byte(sg/n), byte(sb/n), 255
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return media.Still{}, fmt.Errorf("still: encode: %w", err)
	}
	return media.Still{Width: uint32(w), Height: uint32(h), JPEG: buf.Bytes()}, nil
}

// toBlueFirst puts each pixel's blue, green and red in bytes 0, 1 and 2, from CoreGraphics' bitmap info: the alpha
// place in its low 5 bits and the byte order in bits 12 to 14 (2 is 32-bit little-endian).
func toBlueFirst(r raw, info uint32) {
	alphaFirst := map[uint32]bool{2: true, 4: true, 6: true}[info&0x1F]
	little := info&0x7000 == 0x2000
	var b, g, rd int
	switch {
	case little && alphaFirst:
		return
	case little:
		b, g, rd = 1, 2, 3
	case alphaFirst:
		b, g, rd = 3, 2, 1
	default:
		b, g, rd = 2, 1, 0
	}
	for y := range r.height {
		row := r.pix[y*r.stride:]
		for x := range r.width {
			p := row[x*4 : x*4+4]
			p[0], p[1], p[2] = p[b], p[g], p[rd]
		}
	}
}
