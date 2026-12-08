package hardware

import (
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

func cpuName() string { return run("sysctl", "-n", "machdep.cpu.brand_string") }

func memoryBytes() int64 {
	n, _ := strconv.ParseInt(run("sysctl", "-n", "hw.memsize"), 10, 64)
	return n
}

// gpuName is the chip on Apple silicon, where the graphics are part of it. An Intel Mac's is left empty: the system
// profiler is the only thing that names it and takes a second or more, too long for a daemon that is starting.
func gpuName() string {
	if runtime.GOARCH != "arm64" {
		return ""
	}
	return cpuName()
}

func disk(path string) (total, free int64) {
	var st syscall.Statfs_t
	if syscall.Statfs(path, &st) != nil {
		return 0, 0
	}
	return int64(st.Blocks) * int64(st.Bsize), int64(st.Bavail) * int64(st.Bsize)
}

// cpuLoad is the 1-minute load average ("{ 1.42 1.60 1.71 }") as a share of the cores.
func cpuLoad() float64 {
	f := strings.Fields(strings.Trim(run("sysctl", "-n", "vm.loadavg"), "{} "))
	if len(f) == 0 {
		return -1
	}
	return loadShare(f[0])
}

// memoryLoad counts the pages in use (active, wired, compressed) out of all memory, from vm_stat.
func memoryLoad() float64 {
	total := memoryBytes()
	out := run("vm_stat")
	if total == 0 || out == "" {
		return -1
	}
	page := int64(4096)
	if _, rest, ok := strings.Cut(out, "page size of "); ok {
		if n, err := strconv.ParseInt(strings.Fields(rest)[0], 10, 64); err == nil {
			page = n
		}
	}
	var used int64
	for line := range strings.SplitSeq(out, "\n") {
		name, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		switch name {
		case "Pages active", "Pages wired down", "Pages occupied by compressor":
			n, _ := strconv.ParseInt(strings.Trim(v, " ."), 10, 64)
			used += n
		}
	}
	return float64(used*page) / float64(total)
}
