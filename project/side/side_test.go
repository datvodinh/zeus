package side

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/app/shared/computers"
)

func TestWithDefaultsFillsOnlyWhatIsUnset(t *testing.T) {
	t.Parallel()
	got := Config{}.WithDefaults()
	want := Config{
		HandBack: 120 * time.Second, Retention: 30 * 24 * time.Hour, CheckpointKeep: 7 * 24 * time.Hour,
		PullPoll: time.Minute, PullIdle: 10 * time.Minute, ApprovalTTL: 30 * time.Minute, QuestionWait: 2 * time.Minute,
		ScheduleJitter: time.Minute, ScheduleRetryBackoff: 30 * time.Second, CheckpointMaxBytes: 200 << 20,
	}
	if got != want {
		t.Fatalf("defaults:\n got %+v\nwant %+v", got, want)
	}
	set := Config{
		HandBack: 1, Retention: 2, CheckpointKeep: 3, PullPoll: 4, PullIdle: 5, ApprovalTTL: 6, QuestionWait: 7,
		ScheduleJitter: 8, ScheduleRetryBackoff: 9, CheckpointMaxBytes: 10,
		LiveKitURL: "wss://lk", LiveKitKey: "k", LiveKitSecret: "s",
	}
	if got := set.WithDefaults(); got != set {
		t.Fatalf("set values were replaced:\n got %+v\nwant %+v", got, set)
	}
	if got := got.WithDefaults(); got != want {
		t.Fatalf("applying the defaults twice changed them: %+v", got)
	}
}

func TestOwnRunRefusesARunThatDoesNotExist(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	_, err := s.OwnRun(context.Background(), computers.NewMachine("m1", "one", nil), "run_nowhere")
	if codeOf(err) != "not_found" {
		t.Fatalf("got %v, want not_found", err)
	}
}

func TestOwnRunPassesOnAStoreFailureAsItIs(t *testing.T) {
	t.Parallel()
	boom := errors.New("connection reset")
	s, _ := unitSide(fakeDB{err: boom})
	_, err := s.OwnRun(context.Background(), computers.NewMachine("m1", "one", nil), "run_1")
	if !errors.Is(err, boom) || codeOf(err) != "" {
		t.Fatalf("got %v, want the store's own error and no refusal", err)
	}
}
