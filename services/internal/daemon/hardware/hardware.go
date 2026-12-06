// Package hardware reads what this computer has (processor, memory, disk, graphics) and how busy it is, for the
// daemon to report. Each operating system has its own file; what one cannot read stays empty, 0 or below 0.
package hardware

import (
	"context"
	"os"
	"runtime"
	"sync"
	"time"

	pb "example.com/app/services/gen/protocolv1"
)

var (
	once sync.Once
	info *pb.MachineHardware
)

// Info is the computer's hardware. It is read once: none of it changes while the daemon runs.
func Info() *pb.MachineHardware {
	once.Do(func() {
		info = &pb.MachineHardware{Cpu: cpuName(), Cores: int32(runtime.NumCPU()), MemoryBytes: memoryBytes(), Gpu: gpuName()}
		info.DiskBytes, _ = disk(home())
	})
	return info
}

var (
	loadMu sync.Mutex
	load   *pb.MachineLoad
)

// Load is how busy the computer was when Watch last looked; nil before its first look. A share it cannot tell is
// below 0. It never waits: a heartbeat carries it, and a heartbeat must not be late because a reading was slow.
func Load() *pb.MachineLoad {
	loadMu.Lock()
	defer loadMu.Unlock()
	return load
}

// Watch reads the load now and then every interval, until ctx ends.
func Watch(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		_, free := disk(home())
		l := &pb.MachineLoad{Cpu: share(cpuLoad()), Memory: share(memoryLoad()), DiskFreeBytes: free}
		loadMu.Lock()
		load = l
		loadMu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// share keeps a reading in 0..1, and anything below 0 as "not known".
func share(v float64) float64 {
	if v < 0 {
		return -1
	}
	return min(v, 1)
}

// home is the folder whose disk is reported: where the daemon keeps its work.
func home() string {
	if h, err := os.UserHomeDir(); err == nil {
		return h
	}
	return "."
}
