package hardware

import (
	"context"
	"runtime"
	"testing"
	"time"
)

func TestShareKeepsAReadingBetweenZeroAndOneAndUnknownBelowZero(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ in, want float64 }{
		{0, 0}, {0.42, 0.42}, {1, 1}, {1.7, 1}, {250, 1}, {-0.001, -1}, {-1, -1}, {-50, -1},
	} {
		if got := share(c.in); got != c.want {
			t.Errorf("share(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestInfoIsReadOnceAndCountsThisComputersCores(t *testing.T) {
	t.Parallel()
	first := Info()
	if first == nil || first.GetCores() != int32(runtime.NumCPU()) {
		t.Fatalf("Info = %v, want %d cores", first, runtime.NumCPU())
	}
	if Info() != first {
		t.Fatal("a second Info read the hardware again")
	}
	if first.GetMemoryBytes() < 0 || first.GetDiskBytes() < 0 {
		t.Fatalf("Info reports a negative size: %v", first)
	}
}

func TestWatchReadsTheLoadAtOnceAndStopsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		Watch(ctx, time.Hour)
		close(done)
	}()
	deadline := time.Now().Add(30 * time.Second)
	for Load() == nil {
		if time.Now().After(deadline) {
			t.Fatal("Watch never read the load")
		}
		time.Sleep(5 * time.Millisecond)
	}
	l := Load()
	for name, v := range map[string]float64{"cpu": l.GetCpu(), "memory": l.GetMemory()} {
		if v > 1 || (v < 0 && v != -1) {
			t.Errorf("%s load = %v, want a share of 0..1 or -1 for unknown", name, v)
		}
	}
	if l.GetDiskFreeBytes() < 0 {
		t.Errorf("free disk = %d", l.GetDiskFreeBytes())
	}
	cancel()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("Watch did not stop when its context ended")
	}
}
