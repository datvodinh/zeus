package sessions

import (
	"context"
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
