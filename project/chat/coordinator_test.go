package chat

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestAnyStringsKeepsOnlyTheStrings(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   any
		want []string
	}{
		{"nil", nil, nil},
		{"not a list", "a", nil},
		{"a map", map[string]any{"a": "b"}, nil},
		{"strings", []any{"a", "b"}, []string{"a", "b"}},
		{"mixed", []any{"a", 1.0, nil, true, "b", []any{"c"}}, []string{"a", "b"}},
		{"empty", []any{}, nil},
	}
	for _, c := range cases {
		if got := anyStrings(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestNumIsZeroForWhatIsNotANumber(t *testing.T) {
	t.Parallel()
	for _, v := range []any{nil, "7", true, []any{1.0}, 7} {
		if got := num(v); got != 0 {
			t.Errorf("num(%#v) = %v, want 0", v, got)
		}
	}
	if got := num(7.5); got != 7.5 {
		t.Errorf("num(7.5) = %v", got)
	}
}

func TestTurnLimitIsShorterForAPersonsMessage(t *testing.T) {
	t.Parallel()
	if got := turnLimit("chat.message"); got != 3*time.Minute {
		t.Errorf("chat.message: %v, want 3m", got)
	}
	for _, kind := range []string{"thread.message", "project.message", "", "chat.messages"} {
		if got := turnLimit(kind); got != 5*time.Minute {
			t.Errorf("%q: %v, want 5m", kind, got)
		}
	}
}

func TestBudgetLetsAnUnknownWakeThrough(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	for range 50 {
		if err := s.budget("wk_unknown", "read_thread"); err != nil {
			t.Fatalf("a call with no running wake was refused: %v", err)
		}
	}
}

func TestBudgetGivesAChatTurnFiveReads(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	turn := &wakeTurn{kind: "chat.message", start: time.Now()}
	s.wakes.Store("wk_1", turn)
	reads := []string{"list_threads", "read_thread", "memory_read", "files_search", "usage"}
	for _, tool := range reads {
		if err := s.budget("wk_1", tool); err != nil {
			t.Fatalf("%s within the budget: %v", tool, err)
		}
	}
	for range 3 {
		if err := s.budget("wk_1", "fleet"); codeOf(err) != "budget" {
			t.Fatalf("a sixth read: got %v, want budget", err)
		}
	}
	if got := turn.reads.Load(); got != readBudget {
		t.Fatalf("refused reads were counted: %d, want %d", got, readBudget)
	}
	for _, tool := range []string{"post_message", "start_thread", "message_thread", "memory_write", "schedule_create", "nonsense"} {
		if err := s.budget("wk_1", tool); err != nil {
			t.Fatalf("%s is not a read and never counts: %v", tool, err)
		}
	}
}

func TestBudgetDoesNotCapReadsOutsideAChatTurn(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	turn := &wakeTurn{kind: "thread.message", start: time.Now()}
	s.wakes.Store("wk_1", turn)
	for range 4 * readBudget {
		if err := s.budget("wk_1", "read_thread"); err != nil {
			t.Fatalf("a read in a turn no person started was refused: %v", err)
		}
	}
	if got := turn.reads.Load(); got != 4*readBudget {
		t.Fatalf("reads counted %d, want %d", got, 4*readBudget)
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

func TestKickWakesNeverBlocks(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	for range 100 {
		s.kickWakes()
	}
	if n := len(s.wakeKick); n != 1 {
		t.Fatalf("%d kicks queued, want 1", n)
	}
}

func TestWakeThatCouldNotBeQueuedDoesNotKickTheLoop(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	s.Wake(context.Background(), "p1", "chat.message", "{}")
	if n := len(s.wakeKick); n != 0 {
		t.Fatalf("the loop was kicked for a wake the store refused")
	}
}

func TestContextPackOfAnUnknownProjectIsAnError(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	if pack, err := s.contextPack(context.Background(), "nowhere"); err == nil {
		t.Fatalf("got pack %q for a project that does not exist", pack)
	}
}
