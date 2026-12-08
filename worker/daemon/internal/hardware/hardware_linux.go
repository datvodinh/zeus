package hardware

import (
	"os"
	"strconv"
	"strings"
	"syscall"
)

// field is the value of the first "name: value" line of a /proc file; empty when it is not there.
func field(file, name string) string {
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == name {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// kb reads a /proc/meminfo line ("16303412 kB") as bytes.
func kb(name string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSuffix(field("/proc/meminfo", name), " kB"), 10, 64)
	return n * 1024
}

// cpuName is the processor's model; an ARM board names it under "Model" or not at all.
func cpuName() string {
	if n := field("/proc/cpuinfo", "model name"); n != "" {
		return n
	}
	return field("/proc/cpuinfo", "Model")
}

func memoryBytes() int64 { return kb("MemTotal") }

func gpuName() string { return nvidia() }

func disk(path string) (total, free int64) {
	var st syscall.Statfs_t
	if syscall.Statfs(path, &st) != nil {
		return 0, 0
	}
	size := int64(st.Bsize) //nolint:unconvert // its type differs by architecture
	return int64(st.Blocks) * size, int64(st.Bavail) * size
}

func cpuLoad() float64 {
	b, err := os.ReadFile("/proc/loadavg")
	if err != nil || len(strings.Fields(string(b))) == 0 {
		return -1
	}
	return loadShare(strings.Fields(string(b))[0])
}

func memoryLoad() float64 {
	total, free := kb("MemTotal"), kb("MemAvailable")
	if total == 0 {
		return -1
	}
	return float64(total-free) / float64(total)
}
