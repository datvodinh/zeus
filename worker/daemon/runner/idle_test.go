package runner

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

// A new idle time holds from the next time a session goes idle; one that is idle already keeps the time it had.
func TestTheIdleTimeIsReadWhenASessionGoesIdle(t *testing.T) {
	t.Parallel()
	var wait atomic.Int64
	wait.Store(int64(time.Hour))
	d := &Runner{cfg: Config{IdleAfter: func() time.Duration { return time.Duration(wait.Load()) }}}
	told, halt := context.WithCancel(t.Context())
	r := &run{d: d, told: told, halt: halt}
	r.armIdle()
	wait.Store(int64(20 * time.Millisecond))
	select {
	case <-r.told.Done():
		t.Fatal("a session that was idle before took the new time")
	case <-time.After(100 * time.Millisecond):
	}
	r.armIdle()
	select {
	case <-r.told.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the next idle session did not take the new time")
	}
	if r.stopped != "idle" {
		t.Fatalf("stopped for %q", r.stopped)
	}
}
