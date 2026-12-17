package side

import (
	"context"
	"errors"
	"testing"

	"example.com/app/shared/computers"
)

func TestOwnRunPassesOnAStoreFailureAsItIs(t *testing.T) {
	t.Parallel()
	boom := errors.New("connection reset")
	s := unitSide(fakeDB{err: boom})
	_, err := s.OwnRun(context.Background(), computers.NewMachine("m1", "one", nil), "run_1")
	if !errors.Is(err, boom) || codeOf(err) != "" {
		t.Fatalf("got %v, want the store's own error and no refusal", err)
	}
}
