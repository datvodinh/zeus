package capture

import (
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"
)

func openFake(segment, output string) ([]byte, func(), error) {
	m, err := strconv.ParseUint(segment, 10, 64)
	if err != nil {
		return nil, nil, err
	}
	addr, err := windows.MapViewOfFile(windows.Handle(m), windows.FILE_MAP_WRITE, 0, 0, SegmentSize)
	if err != nil {
		return nil, nil, err
	}
	e, err := strconv.ParseUint(output, 10, 64)
	if err != nil {
		return nil, nil, err
	}
	//nolint:govet // MapViewOfFile gives the view's address as a uintptr; the fake keeps it mapped until it exits.
	mem := unsafe.Slice((*byte)(unsafe.Pointer(addr)), SegmentSize)
	return mem, func() { _ = windows.SetEvent(windows.Handle(e)) }, nil
}
