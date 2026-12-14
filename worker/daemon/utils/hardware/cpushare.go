package hardware

// cpuTimes is one reading of the system's processor times: idle, and kernel and user (kernel counts idle too, as
// Windows' GetSystemTimes reports it).
type cpuTimes struct{ idle, kernel, user uint64 }

// busyShare is the share of the time between two readings the processors were busy, or -1 when it cannot tell: no
// earlier reading, or a clock that did not move or went back.
func busyShare(prev, now cpuTimes, ok bool) float64 {
	if !ok || now.kernel < prev.kernel || now.user < prev.user || now.idle < prev.idle {
		return -1
	}
	all := (now.kernel - prev.kernel) + (now.user - prev.user)
	idle := now.idle - prev.idle
	if all == 0 || idle > all {
		return -1
	}
	return float64(all-idle) / float64(all)
}
