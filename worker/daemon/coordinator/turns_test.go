package coordinator

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link"
)

func attempts(s *Service) []int32 {
	var out []int32
	for _, w := range s.Running() {
		out = append(out, w.Attempt)
	}
	return out
}

// started says whether the fake host wrote its arguments to args.
func started(args string) bool {
	_, err := os.Stat(args)
	return err == nil
}

func TestAHandOutRunsOnceAndANewerOneTakesItsPlace(t *testing.T) {
	l, b := connect(t, nil)
	s := wakeService(t, "hang", l)
	args := os.Getenv(fakeArgsEnv)
	life, stop := context.WithCancel(context.Background())
	s.Take(life, &pb.Wake{Id: "w", Attempt: 2, Envelope: "go"})
	eventually(t, "the host to start", func() bool { return started(args) })
	first := s.turns["w"]
	for _, again := range []int32{2, 1} {
		s.Take(life, &pb.Wake{Id: "w", Attempt: again, Envelope: "go"})
		if s.turns["w"] != first || !slices.Equal(attempts(s), []int32{2}) {
			t.Fatalf("hand-out %d began again: %v", again, attempts(s))
		}
	}
	if err := os.Remove(args); err != nil {
		t.Fatal(err)
	}
	s.Take(life, &pb.Wake{Id: "w", Attempt: 3, Envelope: "go"})
	eventually(t, "the newer hand-out's host to start", func() bool { return started(args) })
	select {
	case <-first.over:
	default:
		t.Fatal("the newer hand-out runs beside the one before it")
	}
	if got := attempts(s); !slices.Equal(got, []int32{3}) || s.Count() != 1 {
		t.Fatalf("hand-outs %v run, want the third", got)
	}
	stop()
	s.Wait()
	for _, r := range b.all() {
		if r.GetWakeDone() != nil {
			t.Fatalf("a turn that was stopped reported an end: %v", r)
		}
	}
	if s.Count() != 0 {
		t.Fatalf("hand-outs %v run after the daemon stopped", attempts(s))
	}
}

// A hand-out that comes again after its turn ended does not run: only a newer one does, or one of an older project
// side, which numbers none.
func TestAHandOutThatEndedDoesNotRunAgain(t *testing.T) {
	l, b := connect(t, nil)
	s := wakeService(t, "ok", l)
	ends := func() (out []int32) {
		for _, r := range b.all() {
			if d := r.GetWakeDone(); d != nil {
				out = append(out, d.Attempt)
			}
		}
		return out
	}
	for _, c := range []struct {
		attempt int32
		want    []int32
	}{{1, []int32{1}}, {1, []int32{1}}, {2, []int32{1, 2}}, {0, []int32{1, 2, 0}}, {0, []int32{1, 2, 0, 0}}} {
		runWake(s, &pb.Wake{Id: "w", Attempt: c.attempt, Envelope: "go"})
		if got := ends(); !slices.Equal(got, c.want) {
			t.Fatalf("after hand-out %d the ends are %v, want %v", c.attempt, got, c.want)
		}
	}
	s.turns["w"].ended = time.Now().Add(-remembered - time.Minute)
	runWake(s, &pb.Wake{Id: "other", Attempt: 1, Envelope: "go"})
	if len(s.turns) != 1 {
		t.Fatalf("%d turns are remembered, want the last one only", len(s.turns))
	}
}

func TestATurnsTimeStandsStillWithoutAConnection(t *testing.T) {
	t.Parallel()
	away := link.New("", nil)
	const limit = 50 * time.Millisecond
	ctx, stop := New(Config{Home: t.TempDir()}, quiet(), away).clock(context.Background(), limit)
	defer stop()
	select {
	case <-ctx.Done():
		t.Fatal("the time ran out while the turn could reach nobody")
	case <-time.After(6 * limit):
	}
	l, _ := connect(t, nil)
	ctx, stop = New(Config{Home: t.TempDir()}, quiet(), l).clock(context.Background(), limit)
	defer stop()
	select {
	case <-ctx.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the time never ran out")
	}
}
