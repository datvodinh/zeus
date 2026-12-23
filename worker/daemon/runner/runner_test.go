package runner

import (
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/workplace"
)

// alone is a runner whose computer is linked to nothing.
func alone() *Runner {
	return &Runner{runs: map[string]*run{}, places: workplace.New(workplace.Config{}, nil, nil, nil, nil)}
}

func TestMessagesForARunThatIsNotHereAreDropped(t *testing.T) {
	t.Parallel()
	d := alone()
	d.Input(&pb.RunInput{Run: "gone", Text: "hello"})
	d.Cancel("gone", "cancelled")
	d.SetModel("gone", "big")
	d.PushBranch(t.Context(), &pb.RunPushBranch{Run: "gone"})
	if d.Count() != 0 {
		t.Fatal("a message made a run")
	}
}

func TestStoppingARunTwiceKeepsTheFirstReason(t *testing.T) {
	t.Parallel()
	d := alone()
	r := d.take(assigned("r1", "codex"))
	waits := r.untilStopped(t.Context())
	if waits.Err() != nil {
		t.Fatal("a run that goes on was told to halt")
	}
	d.Cancel("r1", "cancelled")
	d.StopAll("daemon stopping")
	if r.stopped != "cancelled" {
		t.Fatalf("stopped = %q", r.stopped)
	}
	if waits.Err() == nil || r.untilStopped(t.Context()).Err() == nil {
		t.Fatal("a stopped run was not told to halt")
	}
}
