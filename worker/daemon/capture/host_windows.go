package capture

import (
	"fmt"
	"os/exec"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// windowsHost holds an unnamed mapping and two auto-reset events, all inheritable, handed to every start of the fork.
type windowsHost struct {
	mem             []byte
	mapping, view   windows.Handle
	output, control windows.Handle
}

func newHost() (host, error) {
	sa := &windows.SecurityAttributes{InheritHandle: 1}
	sa.Length = uint32(unsafe.Sizeof(*sa))
	h := &windowsHost{}
	var err error
	h.mapping, err = windows.CreateFileMapping(windows.InvalidHandle, sa, windows.PAGE_READWRITE, 0, SegmentSize, nil)
	if err != nil {
		return nil, fmt.Errorf("create the segment: %w", err)
	}
	addr, err := windows.MapViewOfFile(h.mapping, windows.FILE_MAP_WRITE, 0, 0, SegmentSize)
	if err != nil {
		h.close()
		return nil, fmt.Errorf("map the segment: %w", err)
	}
	h.view = windows.Handle(addr)
	//nolint:govet,gosec // G103: MapViewOfFile gives the view's address as a uintptr; the view stays mapped until close.
	h.mem = unsafe.Slice((*byte)(unsafe.Pointer(addr)), SegmentSize)
	if h.output, err = windows.CreateEvent(sa, 0, 0, nil); err != nil {
		h.close()
		return nil, err
	}
	if h.control, err = windows.CreateEvent(sa, 0, 0, nil); err != nil {
		h.close()
		return nil, err
	}
	return h, nil
}

func (h *windowsHost) memory() []byte { return h.mem }

func (h *windowsHost) waitOutput(d time.Duration) {
	_, _ = windows.WaitForSingleObject(h.output, uint32(d.Milliseconds()))
}

func (h *windowsHost) ringControl() { _ = windows.SetEvent(h.control) }

func (h *windowsHost) command(bin string, args []string, display bool) *exec.Cmd {
	num := func(x windows.Handle) string { return strconv.FormatUint(uint64(x), 10) }
	a := []string{"--shm-handle", num(h.mapping), "--output-wake", num(h.output)}
	inherit := []syscall.Handle{syscall.Handle(h.mapping), syscall.Handle(h.output)}
	if display {
		a = append(a, "--control-wake", num(h.control))
		inherit = append(inherit, syscall.Handle(h.control))
	}
	cmd := exec.Command(bin, append(a, args...)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{AdditionalInheritedHandles: inherit, HideWindow: true}
	return cmd
}

func (h *windowsHost) close() {
	if h.view != 0 {
		_ = windows.UnmapViewOfFile(uintptr(h.view))
	}
	for _, x := range []windows.Handle{h.mapping, h.output, h.control} {
		if x != 0 {
			_ = windows.CloseHandle(x)
		}
	}
}
