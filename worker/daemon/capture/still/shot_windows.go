package still

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32       = windows.NewLazySystemDLL("user32.dll")
	gdi32        = windows.NewLazySystemDLL("gdi32.dll")
	getDC        = user32.NewProc("GetDC")
	releaseDC    = user32.NewProc("ReleaseDC")
	enumMonitors = user32.NewProc("EnumDisplayMonitors")
	monitorInfo  = user32.NewProc("GetMonitorInfoW")
	dpiContext   = user32.NewProc("SetProcessDpiAwarenessContext")
	compatibleDC = gdi32.NewProc("CreateCompatibleDC")
	dibSection   = gdi32.NewProc("CreateDIBSection")
	selectObject = gdi32.NewProc("SelectObject")
	bitBlt       = gdi32.NewProc("BitBlt")
	deleteObject = gdi32.NewProc("DeleteObject")
	deleteDC     = gdi32.NewProc("DeleteDC")
)

const (
	srcCopy        = 0x00CC0020
	captureBlt     = 0x40000000
	monitorPrimary = 1
)

type rect struct{ left, top, right, bottom int32 }

type monitorInfoEx struct {
	size    uint32
	monitor rect
	work    rect
	flags   uint32
	device  [32]uint16
}

type bitmapInfoHeader struct {
	size                     uint32
	width, height            int32
	planes, bitCount         uint16
	compression, sizeImage   uint32
	xPerMeter, yPerMeter     int32
	colorsUsed, colorsImport uint32
}

func displayRect(display string) (rect, error) {
	var found rect
	ok := false
	cb := windows.NewCallback(func(m, _, _, _ uintptr) uintptr {
		info := monitorInfoEx{}
		info.size = uint32(unsafe.Sizeof(info))
		//nolint:gosec // G103: GetMonitorInfoW fills the struct it is handed
		if r, _, _ := monitorInfo.Call(m, uintptr(unsafe.Pointer(&info))); r == 0 {
			return 1
		}
		if (display == "" && info.flags&monitorPrimary != 0) || strings.EqualFold(windows.UTF16ToString(info.device[:]), display) {
			found, ok = info.monitor, true
			return 0
		}
		return 1
	})
	_, _, _ = enumMonitors.Call(0, 0, cb, 0)
	if !ok {
		return rect{}, fmt.Errorf("still: no display %q", display)
	}
	return found, nil
}

// grab copies the display's rectangle from the screen into a top-down 32-bit DIB, which GDI writes blue first. On
// a locked desktop the copy fails, and there is no still until the person signs back in.
func grab(display string) (raw, error) {
	const perMonitorV2 = ^uintptr(3)
	_, _, _ = dpiContext.Call(perMonitorV2)
	d, err := displayRect(display)
	if err != nil {
		return raw{}, err
	}
	w, h := int(d.right-d.left), int(d.bottom-d.top)
	screen, _, _ := getDC.Call(0)
	if screen == 0 {
		return raw{}, errors.New("still: no screen to copy")
	}
	defer func() { _, _, _ = releaseDC.Call(0, screen) }()
	mem, _, _ := compatibleDC.Call(screen)
	if mem == 0 {
		return raw{}, errors.New("still: no memory DC")
	}
	defer func() { _, _, _ = deleteDC.Call(mem) }()
	bi := bitmapInfoHeader{width: int32(w), height: -int32(h), planes: 1, bitCount: 32}
	bi.size = uint32(unsafe.Sizeof(bi))
	var bits uintptr
	//nolint:gosec // G103: CreateDIBSection reads the header and writes the pixels' address
	bmp, _, _ := dibSection.Call(mem, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == 0 {
		return raw{}, errors.New("still: no bitmap")
	}
	defer func() { _, _, _ = deleteObject.Call(bmp) }()
	old, _, _ := selectObject.Call(mem, bmp)
	defer func() { _, _, _ = selectObject.Call(mem, old) }()
	if r, _, err := bitBlt.Call(mem, 0, 0, uintptr(w), uintptr(h), screen, uintptr(d.left), uintptr(d.top), srcCopy|captureBlt); r == 0 {
		return raw{}, fmt.Errorf("still: copy the screen: %w", err)
	}
	pix := make([]byte, w*h*4)
	//nolint:govet,gosec // G103: the DIB's pixels, w*h*4 bytes at the address CreateDIBSection gave
	copy(pix, unsafe.Slice((*byte)(unsafe.Pointer(bits)), len(pix)))
	return raw{width: w, height: h, stride: w * 4, pix: pix}, nil
}
