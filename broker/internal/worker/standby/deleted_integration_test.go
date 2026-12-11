//go:build integration

package standby

import (
	"context"
	"slices"
	"testing"

	"example.com/app/shared/common/tunnel"
)

func TestAPassDropsTheCopiesOfADeletedProjectWhereverTheyAreKept(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	s.Gone = fl.Homes.Deleted
	mac := fl.Run(t, "mac", script{tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1"}, "p2": {Project: "p2"}})}.answer)
	fl.Hold(t, "m9", held("p2", "m9", "mac"))
	if err := fl.Homes.Tombstone(context.Background(), "p1", "One", "", nil); err != nil {
		t.Fatal(err)
	}
	s.Pass(context.Background())
	if got := bodies(mac.Frames(tunnel.KindCopyDrop)); !slices.Equal(got, []string{"p1"}) {
		t.Fatalf("dropped %v, want only the deleted project's copy", got)
	}
}
