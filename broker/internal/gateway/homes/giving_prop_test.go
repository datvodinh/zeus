package homes

import (
	"fmt"
	"testing"

	"pgregory.net/rapid"
)

// Bug: a standby copy and a backup read one computer's only snapshot together; the backup was kept empty.
// Property: whatever copies, backups and moves start and end on any computers, one snapshot of a computer is read at
// a time, and a computer is free again once its reader is done.
func TestOneSnapshotOfAComputerIsReadAtATime(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	rapid.Check(t, func(rt *rapid.T) {
		machines := []string{"linux", "mac", "spare"}
		done := map[string]func(){}
		for i := range rapid.IntRange(1, 40).Draw(rt, "steps") {
			m := rapid.SampledFrom(machines).Draw(rt, fmt.Sprintf("machine %d", i))
			if rapid.Bool().Draw(rt, fmt.Sprintf("ends %d", i)) {
				if d := done[m]; d != nil {
					d()
					delete(done, m)
				}
				continue
			}
			d, ok := s.Give(m)
			if reading := done[m] != nil; ok == reading {
				rt.Fatalf("a reader of %s got %v while another was reading: %v", m, ok, reading)
			}
			if ok {
				done[m] = d
			}
		}
		for _, d := range done {
			d()
		}
	})
}
