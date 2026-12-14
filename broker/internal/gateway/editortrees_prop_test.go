package gateway

import (
	"errors"
	"testing"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

// An editor opened while the project's computer runs a daemon from before editor.trees (editor-workspace, 2026-12-15).
// Property: it opens at most the one thread asked for, on the computer asked for, as editors did before; anything
// more is refused with errOldDaemon, never opened unchecked.
func TestAnOldDaemonOpensOneAskedThreadOrNothing(t *testing.T) {
	t.Parallel()
	ids := rapid.SampledFrom([]string{"", "t_1", "t_2", "t_3"})
	rapid.Check(t, func(rt *rapid.T) {
		open := &pb.EditorOpen{
			Machine: rapid.SampledFrom([]string{"m_1", "m_2"}).Draw(rt, "machine"),
			Project: "p_1",
			Thread:  ids.Draw(rt, "thread"),
			Threads: rapid.SliceOfN(ids, 0, 3).Draw(rt, "threads"),
		}
		got, err := oldDaemonTree(open)
		if err != nil {
			if !errors.Is(err, errOldDaemon) || got != nil {
				rt.Fatalf("refusal = (%v, %v), want errOldDaemon and no tree", got, err)
			}
			return
		}
		if len(got) != 1 || got[0].Machine != open.Machine {
			rt.Fatalf("trees = %v, want one on %s", got, open.Machine)
		}
		asked := open.Threads
		if len(asked) == 0 {
			asked = []string{open.Thread}
		}
		if len(asked) != 1 || got[0].Thread != asked[0] || (open.Thread != "" && open.Thread != got[0].Thread) {
			rt.Fatalf("opened %q for thread=%q threads=%v", got[0].Thread, open.Thread, open.Threads)
		}
	})
}
