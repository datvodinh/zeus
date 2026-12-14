package capture

import (
	"os"
	"strconv"
	"syscall"
)

func openFake(segment, output string) ([]byte, func(), error) {
	fd, err := strconv.Atoi(segment)
	if err != nil {
		return nil, nil, err
	}
	mem, err := syscall.Mmap(fd, 0, SegmentSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return nil, nil, err
	}
	w, err := strconv.Atoi(output)
	if err != nil {
		return nil, nil, err
	}
	f := os.NewFile(uintptr(w), "wake")
	return mem, func() { _, _ = f.Write([]byte{1}) }, nil
}
