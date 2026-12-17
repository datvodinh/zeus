package side

import (
	"context"
	"errors"
	"testing"
)

func TestCheckHostDoesNotCallAStoreFailureAMissingComputer(t *testing.T) {
	t.Parallel()
	boom := errors.New("connection reset")
	s := unitSide(fakeDB{err: boom})
	err := (projectsHost{s}).CheckHost(context.Background(), "m1")
	if !errors.Is(err, boom) || codeOf(err) != "" {
		t.Fatalf("got %v, want the store's error and no refusal about the computer", err)
	}
}
