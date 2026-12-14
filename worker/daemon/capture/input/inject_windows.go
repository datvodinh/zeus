package input

import (
	"encoding/binary"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// SendInput's flags and sizes, from winuser.h. An INPUT is 40 bytes on a 64-bit Windows: the type, then the union
// at offset 8.
const (
	inputMouse, inputKeyboard                 = 0, 1
	inputSize                                 = 40
	mouseMove, mouseAbsolute, mouseVirtual    = 0x0001, 0x8000, 0x4000
	mouseWheel, mouseHWheel                   = 0x0800, 0x1000
	keyExtended, keyUp, keyUnicode, keyScan   = 0x0001, 0x0002, 0x0004, 0x0008
	smXVirtual, smYVirtual, smCXVirt, smCYVir = 76, 77, 78, 79
	monitorPrimary                            = 1
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	procSendInput    = user32.NewProc("SendInput")
	procMetrics      = user32.NewProc("GetSystemMetrics")
	procEnumMonitors = user32.NewProc("EnumDisplayMonitors")
	procMonitorInfo  = user32.NewProc("GetMonitorInfoW")
	procDPIContext   = user32.NewProc("SetProcessDpiAwarenessContext")
)

// buttonFlags are each button's down and up flags, and the X button number in mouseData for back and forward.
var buttonFlags = [6]struct{ down, up, data uint32 }{
	1: {0x0002, 0x0004, 0}, 2: {0x0008, 0x0010, 0}, 3: {0x0020, 0x0040, 0}, 4: {0x0080, 0x0100, 1}, 5: {0x0080, 0x0100, 2},
}

type rect struct{ left, top, right, bottom int32 }

type monitorInfoEx struct {
	size    uint32
	monitor rect
	work    rect
	flags   uint32
	device  [32]uint16
}

// win places the pointer by absolute coordinates over the whole virtual desktop, so it lands on the captured display
// whichever display is primary. The process is made per-monitor DPI aware so the rectangles are in pixels.
type win struct {
	display rect
	desk    rect
	log     *slog.Logger
}

func newBackend(display string, log *slog.Logger) (backend, error) {
	const perMonitorV2 = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2, (HANDLE)-4
	_, _, _ = procDPIContext.Call(perMonitorV2)
	w := &win{log: log}
	found := false
	cb := windows.NewCallback(func(m, _, _, _ uintptr) uintptr {
		info := monitorInfoEx{}
		info.size = uint32(unsafe.Sizeof(info))
		//nolint:gosec // G103: GetMonitorInfoW fills the struct it is handed
		if ok, _, _ := procMonitorInfo.Call(m, uintptr(unsafe.Pointer(&info))); ok == 0 {
			return 1
		}
		name := windows.UTF16ToString(info.device[:])
		if (display == "" && info.flags&monitorPrimary != 0) || strings.EqualFold(name, display) {
			w.display, found = info.monitor, true
			return 0
		}
		return 1
	})
	_, _, _ = procEnumMonitors.Call(0, 0, cb, 0)
	if !found {
		return nil, fmt.Errorf("input: no display %q", display)
	}
	metric := func(i uintptr) int32 { v, _, _ := procMetrics.Call(i); return int32(v) }
	x, y := metric(smXVirtual), metric(smYVirtual)
	w.desk = rect{x, y, x + metric(smCXVirt), y + metric(smCYVir)}
	return w, nil
}

func (w *win) send(typ uint32, fill func(u []byte)) {
	var b [inputSize]byte
	binary.LittleEndian.PutUint32(b[:], typ)
	fill(b[8:])
	//nolint:gosec // G103: SendInput reads the one INPUT it is handed
	if n, _, err := procSendInput.Call(1, uintptr(unsafe.Pointer(&b[0])), inputSize); n == 0 {
		w.log.Debug("input: SendInput refused", "err", err)
	}
}

// mouse fills a MOUSEINPUT: dx, dy, mouseData, dwFlags.
func (w *win) mouse(dx, dy int32, data, flags uint32) {
	w.send(inputMouse, func(u []byte) {
		le := binary.LittleEndian
		le.PutUint32(u, uint32(dx))
		le.PutUint32(u[4:], uint32(dy))
		le.PutUint32(u[8:], data)
		le.PutUint32(u[12:], flags)
	})
}

// keyboard fills a KEYBDINPUT: wVk 0, wScan, dwFlags.
func (w *win) keyboard(scan uint16, flags uint32) {
	w.send(inputKeyboard, func(u []byte) {
		binary.LittleEndian.PutUint16(u[2:], scan)
		binary.LittleEndian.PutUint32(u[4:], flags)
	})
}

func (w *win) move(x, y float64, _ byte) {
	d := w.display
	px := float64(d.left) + x*float64(d.right-d.left-1)
	py := float64(d.top) + y*float64(d.bottom-d.top-1)
	nx := (px - float64(w.desk.left)) * 65535 / float64(max(w.desk.right-w.desk.left-1, 1))
	ny := (py - float64(w.desk.top)) * 65535 / float64(max(w.desk.bottom-w.desk.top-1, 1))
	w.mouse(int32(nx+0.5), int32(ny+0.5), 0, mouseMove|mouseAbsolute|mouseVirtual)
}

func (w *win) button(b byte, down bool, _ int) {
	f := buttonFlags[b]
	if down {
		w.mouse(0, 0, f.data, f.down)
	} else {
		w.mouse(0, 0, f.data, f.up)
	}
}

func (w *win) key(c Codes, _ uint16, down bool) {
	flags := uint32(keyScan)
	if c.Win&0xE000 == 0xE000 {
		flags |= keyExtended
	}
	if !down {
		flags |= keyUp
	}
	w.keyboard(c.Win&0xFF, flags)
}

func (w *win) wheel(dx, dy int) {
	if dy != 0 {
		w.mouse(0, 0, uint32(int32(dy)), mouseWheel)
	}
	if dx != 0 {
		w.mouse(0, 0, uint32(int32(dx)), mouseHWheel)
	}
}

func (w *win) text(s string) {
	for _, u := range utf16.Encode([]rune(s)) {
		w.keyboard(u, keyUnicode)
		w.keyboard(u, keyUnicode|keyUp)
	}
}
