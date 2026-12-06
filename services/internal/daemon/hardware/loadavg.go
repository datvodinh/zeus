//go:build darwin || linux

package hardware

import (
	"runtime"
	"strconv"
)

// loadShare turns a 1-minute load average into a share of the cores.
func loadShare(avg string) float64 {
	v, err := strconv.ParseFloat(avg, 64)
	if err != nil {
		return -1
	}
	return v / float64(runtime.NumCPU())
}
