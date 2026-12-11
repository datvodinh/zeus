package standby

import (
	"testing"

	"pgregory.net/rapid"

	"example.com/app/broker/internal/gateway/homes"
	"example.com/app/shared/common/tunnel"
)

// Bug: removing a computer looked at none of its projects, and a copy of a project that went was kept for ever (H7, H9).
// Property: a removed computer's project is taken over only from a copy, offered for restore only with a backup, and
// lost only when nothing of it is kept; a copy is dropped only of a project deleted or in no place.
func TestARemovedComputersProjectIsNeverLeftWithNothing(t *testing.T) {
	t.Parallel()
	computers := []string{"", "m1", "m2", "m3"}
	rapid.Check(t, func(rt *rapid.T) {
		removed := map[string]string{"m1": "linux-1"}
		if rapid.Bool().Draw(rt, "standby removed too") {
			removed["m3"] = "linux-3"
		}
		p := homes.Held{Project: "p1", Machine: "m1", Coordinator: "m1", Standby: rapid.SampledFrom(computers).Draw(rt, "standby")}
		kept := map[string]map[string]tunnel.CopyBegin{}
		schemas := map[string]int64{}
		for _, m := range computers[2:] {
			if _, gone := removed[m]; gone || !rapid.Bool().Draw(rt, m+" running") {
				continue
			}
			schemas[m] = int64(rapid.IntRange(5, 9).Draw(rt, m+" schema"))
			kept[m] = map[string]tunnel.CopyBegin{}
			if rapid.Bool().Draw(rt, m+" keeps a copy") {
				kept[m]["p1"] = tunnel.CopyBegin{Project: "p1", Schema: int64(rapid.IntRange(5, 9).Draw(rt, m+" copy schema"))}
			}
		}
		backed := rapid.Bool().Draw(rt, "backed")

		c, has := kept[p.Standby]["p1"]
		_, standbyGone := removed[p.Standby]
		opens := has && p.Standby != p.Machine && !standbyGone && c.Schema <= schemas[p.Standby]
		_, listed := kept[p.Standby]
		unknown := p.Standby != "" && p.Standby != p.Machine && !standbyGone && !listed
		switch got := removedNext(p, removed, kept, schemas, backed); got {
		case removedTakes:
			if !opens {
				rt.Fatalf("taken over by %q, which keeps no copy it opens", p.Standby)
			}
		case removedRestores:
			if !backed || opens {
				rt.Fatalf("offered for restore: backed %v, a copy the standby opens %v", backed, opens)
			}
		case removedLost:
			if backed || has || unknown {
				rt.Fatalf("listed as lost with a backup %v, a copy %v or a standby away %v", backed, has, unknown)
			}
		case removedWaits:
			if opens {
				rt.Fatal("a standby that keeps a copy it opens waits")
			}
		default:
			rt.Fatalf("step %d", got)
		}

		deleted, read, known := rapid.Bool().Draw(rt, "deleted"), rapid.Bool().Draw(rt, "read"), rapid.Bool().Draw(rt, "known")
		if dropCopy(deleted, read, known) && !deleted && (known || !read) {
			rt.Fatalf("the copy of a project that is not deleted dropped: read %v, known %v", read, known)
		}
	})
}
