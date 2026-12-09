package sessions

import (
	"context"
	"slices"
	"testing"
	"time"

	"example.com/app/shared/db/gen/store"
)

func TestWaitToolRefusesNoIDs(t *testing.T) {
	t.Parallel()
	for name, args := range map[string]map[string]any{
		"missing":      {},
		"empty":        {"ids": []any{}},
		"not a list":   {"ids": "th_2"},
		"no strings":   {"ids": []any{1.0, nil}},
		"with timeout": {"timeout_s": 5.0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := newTestService(&fakeHost{})
			out, err := s.Tool(context.Background(), store.Run{}, store.Thread{ID: "th_1"}, "sessions_wait", args)
			if err == nil || out != "" {
				t.Fatalf("wait = %q, %v, want a refusal", out, err)
			}
			if code := codeOf(t, err); code != "bad_request" {
				t.Fatalf("code = %q, want bad_request", code)
			}
			if len(s.waits.waits) != 0 {
				t.Fatal("a refused wait is still waiting")
			}
		})
	}
}

// waiting registers a wait whose timer never fires within the test.
func waiting(s *Service, thread string, ids ...string) *spawnWait {
	w := &spawnWait{ids: ids, timer: time.NewTimer(time.Hour)}
	s.waits.waits[thread] = w
	return w
}

func TestWaitersForTakesEveryThreadWaitingOnTheFinishedOne(t *testing.T) {
	t.Parallel()
	s := newTestService(&fakeHost{})
	a := waiting(s, "th_a", "th_x", "th_y")
	b := waiting(s, "th_b", "th_y")
	c := waiting(s, "th_c", "th_z")

	got := s.waitersFor("th_y")
	slices.Sort(got)
	if !slices.Equal(got, []string{"th_a", "th_b"}) {
		t.Fatalf("waitersFor = %v, want th_a and th_b", got)
	}
	if a.timer.Stop() || b.timer.Stop() {
		t.Fatal("a woken wait's timeout is still running")
	}
	if !c.timer.Stop() {
		t.Fatal("a wait on another thread lost its timeout")
	}
	if again := s.waitersFor("th_y"); len(again) != 0 {
		t.Fatalf("woken twice: %v", again)
	}
	if left := s.waitersFor("th_x"); len(left) != 0 {
		t.Fatalf("th_a was woken once and is still waiting on th_x: %v", left)
	}
	if _, still := s.waits.waits["th_c"]; !still {
		t.Fatal("the wait on another thread was dropped")
	}
}

// With nobody waiting and no parent to tell there is nothing to deliver, so no hub is reached.
func TestFinishedWithNobodyToTellDeliversNothing(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		t      store.Thread
		parent bool
	}{
		{"a top-level thread", store.Thread{ID: "th_1", State: "working"}, true},
		{"a resolved sub-thread does not tell its parent again", store.Thread{ID: "th_1", State: "done", ParentID: pgvalText("th_0")}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := newTestService(&fakeHost{})
			waiting(s, "th_other", "th_9")
			s.Finished(context.Background(), c.t, "all done", c.parent)
			if _, still := s.waits.waits["th_other"]; !still {
				t.Fatal("a wait on another thread was dropped")
			}
		})
	}
}
