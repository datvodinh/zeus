//go:build integration

package schedules

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestTickTellsHowLateADueScheduleFired(t *testing.T) {
	w := newWorld(t)
	var mu sync.Mutex
	var lates []time.Duration
	w.s.cfg.Late = func(d time.Duration) {
		mu.Lock()
		defer mu.Unlock()
		lates = append(lates, d)
	}
	due, missed := w.set(script("Due")), script("Too old")
	missed.Catchup = "none"
	old := w.set(missed)
	w.exec(`UPDATE schedules SET next_run_at = now() - interval '5 seconds' WHERE id = $1`, due.Id)
	w.exec(`UPDATE schedules SET next_run_at = now() - interval '3 hours' WHERE id = $1`, old.Id)
	w.s.Tick(context.Background())
	w.started()
	mu.Lock()
	defer mu.Unlock()
	if len(lates) != 1 || lates[0] < 5*time.Second || lates[0] > time.Minute {
		t.Fatalf("lates = %v, want the one due schedule about 5 s late and none for the missed one", lates)
	}
}
