package threads

import (
	"testing"

	"example.com/app/shared/db/gen/store"
)

func TestATreeNamesItsBranchAndWhetherItIsFinished(t *testing.T) {
	cases := []struct {
		name               string
		row                store.ListThreadTreesRow
		branch             string
		finished, isActive bool
	}{
		{"repository, working", store.ListThreadTreesRow{ID: "th_a", State: "working", InTurn: true, Needs: []byte(`{"repo":"acme/web"}`)}, "thread/th_a", false, true},
		{"plain folder", store.ListThreadTreesRow{ID: "th_b", State: "review_ready"}, "", false, false},
		{"done", store.ListThreadTreesRow{ID: "th_c", State: "done", Needs: []byte(`{"repo":"acme/web"}`)}, "thread/th_c", true, false},
		{"failed", store.ListThreadTreesRow{ID: "th_d", State: "failed"}, "", true, false},
	}
	for _, c := range cases {
		c.row.TreeMachine, c.row.TreeMachineName, c.row.Title = "m_1", "dev-box", "Fix "+c.name
		got := treeOf(c.row)
		if got.Branch != c.branch || got.Finished != c.finished || got.Active != c.isActive {
			t.Errorf("%s: branch %q finished %v active %v", c.name, got.Branch, got.Finished, got.Active)
		}
		if got.Thread != c.row.ID || got.Title != c.row.Title || got.Machine != "m_1" || got.MachineName != "dev-box" || got.State != c.row.State {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
