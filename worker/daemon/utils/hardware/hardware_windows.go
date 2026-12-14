package hardware

import (
	"os"
	"sync"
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

var (
	cpuMu   sync.Mutex
	cpuPrev cpuTimes
	cpuOK   bool
)

// cpuLoad is the share of time the processors were busy since the last reading (GetSystemTimes); the first reading
// cannot tell.
func cpuLoad() float64 {
	var idle, kernel, user syscall.Filetime
	r, _, _ := kernel32.NewProc("GetSystemTimes").Call(
		uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)), //nolint:gosec // the call's own arguments
	)
	if r == 0 {
		return -1
	}
	now := cpuTimes{idle: ticks(idle), kernel: ticks(kernel), user: ticks(user)}
	cpuMu.Lock()
	defer cpuMu.Unlock()
	v := busyShare(cpuPrev, now, cpuOK)
	cpuPrev, cpuOK = now, true
	return v
}

func ticks(f syscall.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }

func memoryLoad() float64 {
	st, ok := memory()
	if !ok {
		return -1
	}
	return float64(st.load) / 100
}
