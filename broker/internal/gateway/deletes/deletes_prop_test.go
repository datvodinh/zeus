//go:build integration

package deletes

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// A delete cannot be undone (contract-leftovers P4). Property: wherever the project is (the broker, a computer on a
// new or an old daemon, one away), archived, restoring or deleted before or not, a delete is taken exactly when it
// may be, and a refusal leaves the broker's records, the computers and the hooks as they were.
func TestARefusedDeleteChangesNothing(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.fl.Run(t, "old", nil)
	recent := w.fl.Connect(t, "mac", nil)
	recent.Open(t, tunnel.DeleteSchema)
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		id := fmt.Sprintf("p%d", n)
		where := rapid.SampledFrom([]string{"broker", "mac", "old", "linux"}).Draw(rt, "where")
		archived := rapid.Bool().Draw(rt, "archived")
		restoring := where != "broker" && rapid.Bool().Draw(rt, "restoring")
		known := rapid.Bool().Draw(rt, "known")
		if known && where == "broker" {
			w.exec(`INSERT INTO projects (id, name, archived) VALUES ($1, $1, $2)`, id, archived)
		} else if known {
			w.fl.Hold(t, where, &pb.Project{Id: id, Name: id, Archived: archived})
		}
		if restoring {
			w.fl.Homes.SetRestoring(ctx, id, "linux")
		}
		before := w.written()
		asked := len(w.local) + len(w.backups) + len(w.audits) + len(recent.Frames(tunnel.KindProjectDelete))
		err := w.s.Delete(ctx, ada, id)
		may := known && archived && !restoring && where != "old"
		if may != (err == nil) {
			rt.Fatalf("delete of %s on %s (archived %v, restoring %v, known %v): %v", id, where, archived, restoring, known, err)
		}
		if err == nil {
			if again := w.s.Delete(ctx, ada, id); again == nil {
				rt.Fatalf("%s was deleted twice", id)
			}
			return
		}
		if after := w.written(); !slices.Equal(before, after) {
			rt.Fatalf("a refused delete of %s wrote:\nbefore %v\nafter  %v", id, before, after)
		}
		if now := len(w.local) + len(w.backups) + len(w.audits) + len(recent.Frames(tunnel.KindProjectDelete)); now != asked {
			rt.Fatalf("a refused delete of %s asked a hook or a computer", id)
		}
		w.fl.Homes.SetRestoring(ctx, id, "")
	})
}
