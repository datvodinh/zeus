//go:build !darwin && !linux && !windows

package hardware

func cpuName() string { return "" }

func memoryBytes() int64 { return 0 }

func gpuName() string { return "" }

func disk(string) (total, free int64) { return 0, 0 }

func cpuLoad() float64 { return -1 }

func memoryLoad() float64 { return -1 }
