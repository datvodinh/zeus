//go:build integration

package projects

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// A delete is final (contract-leftovers P4). Property: whatever projects there are, archived or not, and whichever
// ids are asked to go in whatever order, a refused delete changes no project, and a taken one leaves no row, shared
// event or blob of its project and every other project whole.
func TestDeleteLeavesOtherProjectsWhole(t *testing.T) {
	w := newWorld(t)
	store := newStore(t)
	recs := Records{Pool: w.pool, Blobs: store}
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		var ids []string
		archived := map[string]bool{}
		for i := range rapid.IntRange(1, 4).Draw(rt, "projects") {
			id := fmt.Sprintf("p%d_%d", n, i)
			archived[id] = rapid.Bool().Draw(rt, "archived")
			w.seedWhole(store, id, archived[id])
			ids = append(ids, id)
		}
		gone := map[string]bool{}
		for range rapid.IntRange(1, 5).Draw(rt, "deletes") {
			target := rapid.SampledFrom(append(slices.Clone(ids), fmt.Sprintf("p%d_unknown", n))).Draw(rt, "target")
			before := map[string][]string{}
			for _, id := range ids {
				before[id] = w.held(store, id)
			}
			err := w.s.Delete(context.Background(), you, target, recs)
			taken := archived[target] && !gone[target]
			if taken != (err == nil) {
				rt.Fatalf("delete %s: %v, archived %v, deleted before %v", target, err, archived[target], gone[target])
			}
			if taken {
				gone[target] = true
			}
			for _, id := range ids {
				after := w.held(store, id)
				switch {
				case gone[id] && len(after) != 0:
					rt.Fatalf("deleted %s still holds %v", id, after)
				case (!taken || id != target) && !slices.Equal(before[id], after):
					rt.Fatalf("deleting %s (taken %v) changed %s:\nbefore %v\nafter  %v", target, taken, id, before[id], after)
				}
			}
		}
	})
}
