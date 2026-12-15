//go:build integration

package forge

import (
	"context"
	"strings"
	"testing"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/seam"
)

// A pull request that changes the policy file merges only once the person allowed it, and the merged file is then
// the one the project side trusts.
func TestCoordinatorMergeOfAPolicyChangeWaitsForThePerson(t *testing.T) {
	for _, allowed := range []bool{false, true} {
		w := newWorld(t)
		p := open(7, "abc")
		p.Base.Ref = stategit.IntegrationBranch
		w.pull("acme/app", p)
		r := w.gh.repo("acme/app")
		r.files = map[int][]seam.File{7: {{Path: "README.md"}, {Path: policyPath, Status: "modified"}}}
		r.bodies = map[string]string{stategit.IntegrationBranch + ":" + policyPath: "mode: ask_every\n"}
		w.h.policyOK = allowed
		got := answer(t, w.s.CoordinatorMerge(context.Background(), "p1", `{"number":7}`))
		if len(w.h.policyAsks) != 1 || w.h.policyAsks[0] != "acme/app@abc" {
			t.Fatalf("asked %v", w.h.policyAsks)
		}
		if !allowed {
			if got["ok"] != false || !strings.Contains(got["error"].(string), "policy") || len(r.merged) != 0 {
				t.Fatalf("not allowed: %v, merged %v", got, r.merged)
			}
			continue
		}
		if got["ok"] != true || len(w.h.policyBodies) != 1 || w.h.policyBodies[0] != "mode: ask_every\n" {
			t.Fatalf("allowed: %v, trusted %v", got, w.h.policyBodies)
		}
	}
}

// A pull request that leaves the policy file alone does not ask.
func TestCoordinatorMergeWithoutAPolicyChangeDoesNotAsk(t *testing.T) {
	w := newWorld(t)
	p := open(7, "abc")
	p.Base.Ref = stategit.IntegrationBranch
	w.pull("acme/app", p)
	w.gh.repo("acme/app").files = map[int][]seam.File{7: {{Path: "README.md"}}}
	if got := answer(t, w.s.CoordinatorMerge(context.Background(), "p1", `{"number":7}`)); got["ok"] != true || len(w.h.policyAsks) != 0 {
		t.Fatalf("answer %v, asked %v", got, w.h.policyAsks)
	}
}
