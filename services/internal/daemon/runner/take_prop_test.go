package runner

import (
	"fmt"
	"slices"
	"testing"

	"pgregory.net/rapid"

	pb "example.com/app/services/gen/protocolv1"
)

// Bug: a message sent to a thread right after it started was lost without a trace. The daemon handed the
// assignment and the message that followed to two goroutines, and when the message's ran first the run was not
// known yet and the message was dropped (found by sessions.spec.ts failing about one run in seven).
// Property: for any runs and any messages, each sent after its run's assignment, every message is kept for its run
// in the order it came, before any harness has started.
func TestAMessageAfterTheAssignmentFindsTheRun(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		d := &Runner{runs: map[string]*run{}}
		want := map[string][]string{}
		assigned := []string{}
		steps := rapid.IntRange(1, 40).Draw(t, "steps")
		for i := range steps {
			if len(assigned) == 0 || rapid.IntRange(0, 3).Draw(t, "assign") == 0 {
				id := fmt.Sprintf("run_%d", len(assigned))
				if rapid.Bool().Draw(t, "again") && len(assigned) > 0 {
					// The same assignment twice leaves the run that is here alone.
					id = rapid.SampledFrom(assigned).Draw(t, "known")
				} else {
					assigned = append(assigned, id)
				}
				d.take(&pb.RunAssigned{Run: &pb.Run{Id: id}})
				continue
			}
			id := rapid.SampledFrom(assigned).Draw(t, "run")
			text := fmt.Sprintf("message %d", i)
			d.Input(&pb.RunInput{Run: id, Text: text, Trust: "human"})
			want[id] = append(want[id], text)
		}
		for _, id := range assigned {
			r := d.run(id)
			if r == nil {
				t.Fatalf("run %s is not known", id)
			}
			if !slices.Equal(r.early, want[id]) {
				t.Fatalf("run %s kept %q, want %q", id, r.early, want[id])
			}
		}
	})
}
