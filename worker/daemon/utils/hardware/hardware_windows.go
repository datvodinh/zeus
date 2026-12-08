package hardware

import (
	"os"
	"syscall"
	"unsafe"
)

var kernel32 = syscall.NewLazyDLL("kernel32.dll")

// memoryStatus is MEMORYSTATUSEX: the share of memory in use, then the totals in bytes.
type memoryStatus struct {
	length uint32
	load   uint32
	total  uint64
	avail  uint64
	_      [5]uint64
}

func memory() (memoryStatus, bool) {
	var st memoryStatus
	st.length = uint32(unsafe.Sizeof(st))
	r, _, _ := kernel32.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&st))) //nolint:gosec // the call's own struct
	return st, r != 0
}

func cpuName() string { return os.Getenv("PROCESSOR_IDENTIFIER") }

func memoryBytes() int64 {
	st, ok := memory()
	if !ok {
		return 0
	}
	return int64(st.total)
}

func gpuName() string { return nvidia() }

func disk(path string) (total, free int64) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0
	}
	var avail, all, allFree uint64
	r, _, _ := kernel32.NewProc("GetDiskFreeSpaceExW").Call(
		uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&avail)), uintptr(unsafe.Pointer(&all)), uintptr(unsafe.Pointer(&allFree)), //nolint:gosec // the call's own arguments
	)
	if r == 0 {
		return 0, 0
	}
	return int64(all), int64(avail)
}

// cpuLoad is not read on Windows yet.
func cpuLoad() float64 { return -1 }

func memoryLoad() float64 {
	st, ok := memory()
	if !ok {
		return -1
	}
	return float64(st.load) / 100
}
