//go:build integration

package standby

import (
	"slices"
	"testing"

	"example.com/app/shared/common/tunnel"
)

// A copy of a project no computer holds is dropped on the next pass; the copies of a project on a computer and of
// one lost with its computer stay.
func TestACopyOfAGoneProjectIsDropped(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	mac := fl.Run(t, "mac", script{tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{
		"gone": {Project: "gone"}, "held": {Project: "held"}, "lost": {Project: "lost"},
	})}.answer)
	fl.Run(t, "m1", nil)
	fl.Hold(t, "m1", held("held", "m1", "mac"))
	fl.Hold(t, "m9", held("lost", "m9", "mac"))

	s.Pass(t.Context())

	if got := bodies(mac.Frames(tunnel.KindCopyDrop)); !slices.Equal(got, []string{"gone"}) {
		t.Fatalf("dropped %v, want only the copy of the project that is gone", got)
	}
}
