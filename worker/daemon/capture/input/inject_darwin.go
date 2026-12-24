package input

import (
	"fmt"
	"log/slog"
	"strconv"
	"unicode/utf16"

	"github.com/ebitengine/purego"

	"example.com/app/shared/media"
)

// CoreGraphics' event types, fields, flags and units, from CGEventTypes.h.
const (
	evLeftDown, evLeftUp, evRightDown, evRightUp = 1, 2, 3, 4
	evMoved, evLeftDragged, evRightDragged       = 5, 6, 7
	evOtherDown, evOtherUp, evOtherDragged       = 25, 26, 27
	fieldClickState, fieldButtonNumber           = 1, 3
	hidSystemState, hidEventTap, scrollPixel     = 1, 0, 0
	flagShift, flagControl                       = 0x20000, 0x40000
	flagAlternate, flagCommand                   = 0x80000, 0x100000
	maxUnicodeChunk                              = 20
	pixelsPerNotch                               = 10
)

type cgPoint struct{ X, Y float64 }

type cgRect struct{ Origin, Size cgPoint }

var cg struct {
	mainDisplay   func() uint32
	displayBounds func(uint32) cgRect
	sourceCreate  func(int32) uintptr
	mouseEvent    func(src uintptr, typ uint32, x, y float64, button uint32) uintptr
	keyboardEvent func(src uintptr, key uint16, down bool) uintptr
	scrollEvent   func(src uintptr, units, count uint32, w1, w2, w3 int32) uintptr
	setIntField   func(ev uintptr, field uint32, v int64)
	setFlags      func(ev uintptr, flags uint64)
	setUnicode    func(ev uintptr, n uint64, s *uint16)
	post          func(tap uint32, ev uintptr)
	release       func(uintptr)
	trusted       func() bool
}

func load() error {
	lib := func(path string) (uintptr, error) { return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL) }
	g, err := lib("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics")
	if err != nil {
		return err
	}
	f, err := lib("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation")
	if err != nil {
		return err
	}
	a, err := lib("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices")
	if err != nil {
		return err
	}
	purego.RegisterLibFunc(&cg.mainDisplay, g, "CGMainDisplayID")
	purego.RegisterLibFunc(&cg.displayBounds, g, "CGDisplayBounds")
	purego.RegisterLibFunc(&cg.sourceCreate, g, "CGEventSourceCreate")
	purego.RegisterLibFunc(&cg.mouseEvent, g, "CGEventCreateMouseEvent")
	purego.RegisterLibFunc(&cg.keyboardEvent, g, "CGEventCreateKeyboardEvent")
	purego.RegisterLibFunc(&cg.scrollEvent, g, "CGEventCreateScrollWheelEvent2")
	purego.RegisterLibFunc(&cg.setIntField, g, "CGEventSetIntegerValueField")
	purego.RegisterLibFunc(&cg.setFlags, g, "CGEventSetFlags")
	purego.RegisterLibFunc(&cg.setUnicode, g, "CGEventKeyboardSetUnicodeString")
	purego.RegisterLibFunc(&cg.post, g, "CGEventPost")
	purego.RegisterLibFunc(&cg.release, f, "CFRelease")
	purego.RegisterLibFunc(&cg.trusted, a, "AXIsProcessTrusted")
	return nil
}

// darwin posts at the HID level, so the event goes where a real mouse or keyboard's would.
type darwin struct {
	src     uintptr
	bounds  cgRect
	at      cgPoint
	flags   uint64
	scrollX int
	scrollY int
}

func newBackend(display string, log *slog.Logger) (backend, error) {
	if err := load(); err != nil {
		return nil, fmt.Errorf("input: load CoreGraphics: %w", err)
	}
	id := cg.mainDisplay()
	if display != "" {
		n, err := strconv.ParseUint(display, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("input: display %q is not a CGDirectDisplayID", display)
		}
		id = uint32(n)
	}
	if !cg.trusted() {
		log.Warn("input: this process has no Accessibility grant; macOS drops its events")
	}
	d := &darwin{src: cg.sourceCreate(hidSystemState), bounds: cg.displayBounds(id)}
	d.at = cgPoint{d.bounds.Origin.X + d.bounds.Size.X/2, d.bounds.Origin.Y + d.bounds.Size.Y/2}
	return d, nil
}

func (d *darwin) postMouse(typ uint32, button uint32, clicks int) {
	ev := cg.mouseEvent(d.src, typ, d.at.X, d.at.Y, button)
	if ev == 0 {
		return
	}
	defer cg.release(ev)
	if typ >= evOtherDown {
		cg.setIntField(ev, fieldButtonNumber, int64(button))
	}
	if clicks > 0 {
		cg.setIntField(ev, fieldClickState, int64(clicks))
	}
	cg.setFlags(ev, d.flags)
	cg.post(hidEventTap, ev)
}

func (d *darwin) move(x, y float64, held byte) {
	d.at = cgPoint{d.bounds.Origin.X + x*(d.bounds.Size.X-1), d.bounds.Origin.Y + y*(d.bounds.Size.Y-1)}
	switch {
	case held&1 != 0:
		d.postMouse(evLeftDragged, 0, 0)
	case held&2 != 0:
		d.postMouse(evRightDragged, 1, 0)
	case held != 0:
		d.postMouse(evOtherDragged, otherButton(held), 0)
	default:
		d.postMouse(evMoved, 0, 0)
	}
}

// otherButton is the lowest of the middle, back and forward buttons held, in CoreGraphics' numbering (2, 3, 4).
func otherButton(held byte) uint32 {
	for b := uint32(2); b <= 4; b++ {
		if held&(1<<b) != 0 {
			return b
		}
	}
	return 2
}

func (d *darwin) button(b byte, down bool, clicks int) {
	switch {
	case b == 1 && down:
		d.postMouse(evLeftDown, 0, clicks)
	case b == 1:
		d.postMouse(evLeftUp, 0, clicks)
	case b == 2 && down:
		d.postMouse(evRightDown, 1, clicks)
	case b == 2:
		d.postMouse(evRightUp, 1, clicks)
	case down:
		d.postMouse(evOtherDown, uint32(b-1), clicks)
	default:
		d.postMouse(evOtherUp, uint32(b-1), clicks)
	}
}

func modifierFlag(usage uint16) uint64 {
	switch usage {
	case usageLeftShift, usageRightShift:
		return flagShift
	case usageLeftCtrl, usageRightCtrl:
		return flagControl
	case usageLeftAlt, usageRightAlt:
		return flagAlternate
	case usageLeftMeta, usageRightMeta:
		return flagCommand
	}
	return 0
}

// key sets the modifier flags on every event itself: a posted modifier key does not set them for the events after.
func (d *darwin) key(c Codes, usage uint16, down bool) {
	if c.Mac == NoMac {
		return
	}
	if f := modifierFlag(usage); f != 0 {
		if down {
			d.flags |= f
		} else {
			d.flags &^= f
		}
	}
	ev := cg.keyboardEvent(d.src, c.Mac, down)
	if ev == 0 {
		return
	}
	defer cg.release(ev)
	cg.setFlags(ev, d.flags)
	cg.post(hidEventTap, ev)
}

// wheel scrolls in pixels, a notch taken as ten, keeping what a short move leaves over for the next. CoreGraphics
// scrolls left for a positive horizontal value, where Windows scrolls right.
func (d *darwin) wheel(dx, dy int) {
	d.scrollX += dx * pixelsPerNotch
	d.scrollY += dy * pixelsPerNotch
	px, py := d.scrollX/media.WheelNotch, d.scrollY/media.WheelNotch
	d.scrollX -= px * media.WheelNotch
	d.scrollY -= py * media.WheelNotch
	if px == 0 && py == 0 {
		return
	}
	ev := cg.scrollEvent(d.src, scrollPixel, 2, int32(py), int32(-px), 0)
	if ev == 0 {
		return
	}
	defer cg.release(ev)
	cg.post(hidEventTap, ev)
}

// text types the string as Unicode on a key with no code of its own, a few UTF-16 units an event.
func (d *darwin) text(s string) {
	units := utf16.Encode([]rune(s))
	for len(units) > 0 {
		n := min(len(units), maxUnicodeChunk)
		for _, down := range []bool{true, false} {
			ev := cg.keyboardEvent(d.src, 0, down)
			if ev == 0 {
				return
			}
			cg.setUnicode(ev, uint64(n), &units[0])
			cg.setFlags(ev, 0)
			cg.post(hidEventTap, ev)
			cg.release(ev)
		}
		units = units[n:]
	}
}
