package chat

import (
	"context"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestBudgetLetsACallOutsideATurnThrough(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	for range 50 {
		if _, err := s.coordTool(context.Background(), nil, &pb.CoordToolCall{Tool: "usage"}); err != nil {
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
		turn := &wakeTurn{kind: c.kind, start: time.Now().Add(-c.age)}
		for _, tool := range []string{"post_message", "read_thread"} {
			err := turn.budget(context.Background(), &pb.CoordToolCall{Tool: tool})
			if c.over && codeOf(err) != "budget" {
				t.Errorf("%s after %v, %s: got %v, want budget", c.kind, c.age, tool, err)
			}
			if !c.over && err != nil {
				t.Errorf("%s after %v, %s: refused: %v", c.kind, c.age, tool, err)
			}
			// A computer that numbers its calls keeps the time itself: it stops the clock while it has no connection.
			if err := turn.budget(context.Background(), &pb.CoordToolCall{Tool: tool, Call: 1}); err != nil {
				t.Errorf("%s after %v, a numbered %s: refused: %v", c.kind, c.age, tool, err)
			}
		}
	}
}
