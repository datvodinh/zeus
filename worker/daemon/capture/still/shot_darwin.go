package still

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// CGDisplayCreateImage is gone from the macOS 15 SDK's headers but still in CoreGraphics, and dlsym finds it; if a
// later macOS drops it, ScreenCaptureKit's SCScreenshotManager takes its place.
var cg struct {
	once        sync.Once
	err         error
	mainDisplay func() uint32
	create      func(uint32) uintptr
	width       func(uintptr) uint64
	height      func(uintptr) uint64
	stride      func(uintptr) uint64
	bits        func(uintptr) uint64
	info        func(uintptr) uint32
	provider    func(uintptr) uintptr
	copyData    func(uintptr) uintptr
	bytePtr     func(uintptr) *byte
	length      func(uintptr) int64
	release     func(uintptr)
}

func load() error {
	cg.once.Do(func() {
		g, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW)
		if err != nil {
			cg.err = err
			return
		}
		f, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW)
		if err != nil {
			cg.err = err
			return
		}
		if sym, _ := purego.Dlsym(g, "CGDisplayCreateImage"); sym == 0 {
			cg.err = errors.New("still: this macOS has no CGDisplayCreateImage")
			return
		}
		purego.RegisterLibFunc(&cg.mainDisplay, g, "CGMainDisplayID")
		purego.RegisterLibFunc(&cg.create, g, "CGDisplayCreateImage")
		purego.RegisterLibFunc(&cg.width, g, "CGImageGetWidth")
		purego.RegisterLibFunc(&cg.height, g, "CGImageGetHeight")
		purego.RegisterLibFunc(&cg.stride, g, "CGImageGetBytesPerRow")
		purego.RegisterLibFunc(&cg.bits, g, "CGImageGetBitsPerPixel")
		purego.RegisterLibFunc(&cg.info, g, "CGImageGetBitmapInfo")
		purego.RegisterLibFunc(&cg.provider, g, "CGImageGetDataProvider")
		purego.RegisterLibFunc(&cg.copyData, g, "CGDataProviderCopyData")
		purego.RegisterLibFunc(&cg.bytePtr, f, "CFDataGetBytePtr")
		purego.RegisterLibFunc(&cg.length, f, "CFDataGetLength")
		purego.RegisterLibFunc(&cg.release, f, "CFRelease")
	})
	return cg.err
}

// grab needs the Screen Recording grant; without it macOS gives the desktop picture with no windows on it.
func grab(display string) (raw, error) {
	if err := load(); err != nil {
		return raw{}, err
	}
	id := cg.mainDisplay()
	if display != "" {
		n, err := strconv.ParseUint(display, 10, 32)
		if err != nil {
			return raw{}, fmt.Errorf("still: display %q is not a CGDirectDisplayID", display)
		}
		id = uint32(n)
	}
	img := cg.create(id)
	if img == 0 {
		return raw{}, fmt.Errorf("still: no picture of display %d", id)
	}
	defer cg.release(img)
	if cg.bits(img) != 32 {
		return raw{}, errPicture
	}
	data := cg.copyData(cg.provider(img))
	if data == 0 {
		return raw{}, errors.New("still: no pixels in the picture")
	}
	defer cg.release(data)
	n := int(cg.length(data))
	pix := make([]byte, n)
	copy(pix, unsafe.Slice(cg.bytePtr(data), n)) //nolint:gosec // G103: the CFData's n bytes, copied before release
	r := raw{width: int(cg.width(img)), height: int(cg.height(img)), stride: int(cg.stride(img)), pix: pix}
	toBlueFirst(r, cg.info(img))
	return r, nil
}
