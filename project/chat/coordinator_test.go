package chat

import (
	"testing"
	"time"
)

func TestBudgetLetsAnUnknownWakeThrough(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	for range 50 {
		if err := s.budget("wk_unknown", "read_thread"); err != nil {
			t.Fatalf("a call with no running wake was refused: %v", err)
		}
	}
}

func TestBudgetRefusesEveryCallOnceTheTurnIsOver(t *testing.T) {
	t.Parallel()
	cases := []struct {
		kind string
		age  time.Duration
		over bool
	}{
		{"chat.message", chatTurn, false},
		{"chat.message", chatTurn + 31*time.Second, true},
		{"thread.message", chatTurn + 31*time.Second, false},
		{"thread.message", otherTurn + 31*time.Second, true},
	}
	for _, c := range cases {
		s := unitCoordinator(&fakeHost{})
		s.wakes.Store("wk_1", &wakeTurn{kind: c.kind, start: time.Now().Add(-c.age)})
		for _, tool := range []string{"post_message", "read_thread"} {
			err := s.budget("wk_1", tool)
			if c.over && codeOf(err) != "budget" {
				t.Errorf("%s after %v, %s: got %v, want budget", c.kind, c.age, tool, err)
			}
			if !c.over && err != nil {
				t.Errorf("%s after %v, %s: refused: %v", c.kind, c.age, tool, err)
			}
		}
	}
}
