package side

import (
	"context"
	"testing"
)

func TestThreadEgressOfAThreadNoScheduleStartedAndNoConnectionIsNothing(t *testing.T) {
	t.Parallel()
	s := unitSide(fakeDB{})
	if got := (inboxHost{s}).ThreadEgress(context.Background(), "t1"); got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}
