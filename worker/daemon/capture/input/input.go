// Package input puts a person's input onto the captured display: CGEvent on macOS, SendInput on Windows, both called
// into the system's own libraries without cgo. It keeps what is held so a driver who leaves leaves nothing pressed.
package input

import (
	"log/slog"
	"slices"
	"time"

	"example.com/app/shared/media"
)

// backend is a platform's way in. Move takes the pointer's place over the display as fractions, with the buttons
// held as a bit set (bit b-1 for button b), since macOS posts a drag rather than a move while one is down.
type backend interface {
	move(x, y float64, held byte)
	button(b byte, down bool, clicks int)
	key(c Codes, usage uint16, down bool)
	wheel(dx, dy int)
	text(s string)
}

const (
	clickWindow = 500 * time.Millisecond
	maxClicks   = 3
)

// Injector applies input in order; it is used from one goroutine.
type Injector struct {
	b       backend
	keys    []uint16
	buttons byte
	last    byte
	lastAt  time.Time
	clicks  int
	now     func() time.Time
}

func newInjector(b backend) *Injector { return &Injector{b: b, now: time.Now} }

// New opens input for display, in the fork's name for it; empty is the main display.
func New(display string, log *slog.Logger) (*Injector, error) {
	b, err := newBackend(display, log)
	if err != nil {
		return nil, err
	}
	return newInjector(b), nil
}

// Apply puts one input event onto the display. A key with no code on this platform, and an up for a key or button
// not held, are dropped.
func (j *Injector) Apply(in media.Input) {
	switch in.Op {
	case media.InputMove:
		j.last = 0
		j.b.move(float64(in.X)/65535, float64(in.Y)/65535, j.buttons)
	case media.InputButtonDown:
		j.press(in.Button)
	case media.InputButtonUp:
		bit := byte(1) << (in.Button - 1)
		if j.buttons&bit == 0 {
			return
		}
		j.buttons &^= bit
		j.b.button(in.Button, false, j.clicks)
	case media.InputKeyDown:
		c, ok := codes[in.Key]
		if !ok {
			return
		}
		if !slices.Contains(j.keys, in.Key) {
			j.keys = append(j.keys, in.Key)
		}
		j.b.key(c, in.Key, true)
	case media.InputKeyUp:
		i := slices.Index(j.keys, in.Key)
		if i < 0 {
			return
		}
		j.keys = slices.Delete(j.keys, i, i+1)
		j.b.key(codes[in.Key], in.Key, false)
	case media.InputWheel:
		j.b.wheel(int(in.DX), int(in.DY))
	case media.InputText:
		j.b.text(in.Text)
	case media.InputReleaseAll:
		j.ReleaseAll()
	}
}

func (j *Injector) press(b byte) {
	now := j.now()
	if b == j.last && now.Sub(j.lastAt) < clickWindow && j.clicks < maxClicks {
		j.clicks++
	} else {
		j.clicks = 1
	}
	j.last, j.lastAt = b, now
	j.buttons |= 1 << (b - 1)
	j.b.button(b, true, j.clicks)
}

// ReleaseAll lets go of every button, then every key, last pressed first.
func (j *Injector) ReleaseAll() {
	for b := media.ButtonLeft; b <= media.ButtonForward; b++ {
		if j.buttons&(1<<(b-1)) != 0 {
			j.b.button(b, false, j.clicks)
		}
	}
	j.buttons = 0
	for _, k := range slices.Backward(j.keys) {
		j.b.key(codes[k], k, false)
	}
	j.keys = j.keys[:0]
}
