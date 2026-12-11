//go:build integration

package clock

import (
	"testing"
	"time"

	"example.com/app/shared/db/dbtest"
)

// A broker reads the last tick of the one before it, and when each computer was last heard.
func TestAStartReadsTheTickBeforeIt(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	first, err := Start(t.Context(), pool)
	if err != nil {
		t.Fatalf("first start: %v", err)
	}
	if !first.Before.IsZero() {
		t.Fatalf("the first broker read a tick before it: %v", first.Before)
	}
	first.ticked = time.Time{}
	first.Tick(t.Context())
	last := first.ticked
	first.Tick(t.Context())
	if !first.ticked.Equal(last) {
		t.Fatal("ticked again before Every")
	}

	second, err := Start(t.Context(), pool)
	if err != nil {
		t.Fatalf("second start: %v", err)
	}
	if d := second.Before.Sub(last); d < -time.Millisecond || d > time.Millisecond {
		t.Fatalf("the second broker read the tick %v, want %v", second.Before, last)
	}

	if _, err := pool.Exec(t.Context(), `INSERT INTO machines (id, name, role, public_key, last_seen) VALUES
		('heard', 'heard', 'code', 'a', now() - interval '1 hour'), ('never', 'never', 'code', 'b', NULL)`); err != nil {
		t.Fatal(err)
	}
	seen, err := second.LastSeen(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, has := seen["never"]; has || len(seen) != 1 || time.Since(seen["heard"]) < 50*time.Minute {
		t.Fatalf("last seen %v", seen)
	}
}
