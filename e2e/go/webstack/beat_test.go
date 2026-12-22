package webstack

import (
	"runtime"
	"time"
)

// beat is how often a computer tells its broker it is there; missing two takes it offline, and its screen with it. The
// stack's own second is too short for a hosted Mac, which stalls that long under the iPhone's simulator.
func beat() time.Duration {
	if runtime.GOOS == "darwin" {
		return 5 * time.Second
	}
	return 0
}
