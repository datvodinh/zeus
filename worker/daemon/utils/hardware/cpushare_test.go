package hardware

import "testing"

func TestBusyShareIsTheBusyTimeBetweenTwoReadings(t *testing.T) {
	t.Parallel()
	prev := cpuTimes{idle: 100, kernel: 150, user: 50}
	for _, c := range []struct {
		name string
		now  cpuTimes
		ok   bool
		want float64
	}{
		{"a quarter busy", cpuTimes{idle: 175, kernel: 225, user: 75}, true, 0.25},
		{"all busy", cpuTimes{idle: 100, kernel: 160, user: 90}, true, 1},
		{"all idle", cpuTimes{idle: 200, kernel: 250, user: 50}, true, 0},
		{"no earlier reading", cpuTimes{idle: 175, kernel: 225, user: 75}, false, -1},
		{"no time passed", prev, true, -1},
		{"a clock went back", cpuTimes{idle: 90, kernel: 225, user: 75}, true, -1},
		{"more idle than time", cpuTimes{idle: 500, kernel: 160, user: 50}, true, -1},
	} {
		if got := busyShare(prev, c.now, c.ok); got != c.want {
			t.Errorf("%s: busyShare = %v, want %v", c.name, got, c.want)
		}
	}
}
