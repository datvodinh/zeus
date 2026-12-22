package homes

import (
	"fmt"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a last frame from the connection a computer had before closed the home on its new one, and its projects were
// away until it connected again.
// Property: whatever frames still come on the sessions a computer had before, and in whatever order, the home stays on
// the newest session.
func TestAReplacedSessionNeverTakesTheHomeBack(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		id := fmt.Sprintf("home-%d", n)
		var sessions []*far
		for range rapid.IntRange(2, 4).Draw(rt, "sessions") {
			sessions = append(sessions, ready(t, s, id))
		}
		newest := sessions[len(sessions)-1]
		kinds := rapid.SampledFrom([]string{tunnel.Reply, tunnel.KindEmit, tunnel.KindControl})
		for range rapid.IntRange(1, 6).Draw(rt, "late frames") {
			from := sessions[rapid.IntRange(0, len(sessions)-2).Draw(rt, "session")]
			s.FromHost(t.Context(), from.d, &pb.HostFrame{Kind: kinds.Draw(rt, "kind"), Id: "late"})
			if !s.Running(id) || s.of(newest.d) == nil || s.of(from.d) != nil {
				rt.Fatalf("a frame on an earlier session took the home from the newest")
			}
		}
	})
}
