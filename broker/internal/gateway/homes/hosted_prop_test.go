//go:build integration

package homes

import (
	"fmt"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a project carried to its coordinator's computer was not among the projects it hosts until its row came.
// Property: whatever the order of records reaching computers and rows sent, a computer hosts each project whose last
// row names it as coordinator, and each whose records reached it before any row.
func TestACarriedProjectIsHostedBeforeItsRowArrives(t *testing.T) {
	t.Parallel()
	s := newService(t, dbtest.Pool(t))
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		machines := []string{fmt.Sprintf("m%d-a", n), fmt.Sprintf("m%d-b", n), fmt.Sprintf("m%d-c", n)}
		projects := []string{fmt.Sprintf("p%d-1", n), fmt.Sprintf("p%d-2", n), fmt.Sprintf("p%d-3", n)}
		home, coordinator, sent := map[string]string{}, map[string]string{}, map[string]bool{}
		steps := rapid.IntRange(1, 12).Draw(rt, "steps")
		for range steps {
			p := rapid.SampledFrom(projects).Draw(rt, "project")
			m := rapid.SampledFrom(machines).Draw(rt, "machine")
			if home[p] == "" || rapid.Bool().Draw(rt, "records move") {
				if err := s.SetProjectHome(t.Context(), p, m); err != nil {
					rt.Fatalf("project home: %v", err)
				}
				home[p] = m
				if !sent[p] {
					coordinator[p] = m
				}
			} else {
				s.SaveProject(t.Context(), &pb.Project{Id: p, Name: p, CoordinatorMachine: m})
				coordinator[p], sent[p] = m, true
			}
			for _, on := range machines {
				var want []string
				for _, q := range projects {
					if home[q] != "" && coordinator[q] == on {
						want = append(want, q)
					}
				}
				got := s.HostedOn(t.Context(), on)
				got = slices.DeleteFunc(got, func(q string) bool { return !slices.Contains(projects, q) })
				slices.Sort(got)
				if !slices.Equal(got, want) {
					rt.Fatalf("%s hosts %v, want %v (homes %v, coordinators %v)", on, got, want, home, coordinator)
				}
			}
		}
	})
}
