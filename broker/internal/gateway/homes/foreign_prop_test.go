//go:build integration

package homes

import (
	"fmt"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a project made under another broker had no home here, so every request about it was "no such project".
// Property: a project's home is the one set, else the first computer that sent its row; a row never moves a project
// and a deleted project gets no home.
func TestAProjectInNoPlaceIsOnTheFirstComputerThatSendsItsRow(t *testing.T) {
	t.Parallel()
	s := newService(t, dbtest.Pool(t))
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		machines := []string{fmt.Sprintf("m%d-a", n), fmt.Sprintf("m%d-b", n)}
		projects := []string{fmt.Sprintf("p%d-1", n), fmt.Sprintf("p%d-2", n)}
		home, gone := map[string]string{}, map[string]bool{}
		for range rapid.IntRange(1, 10).Draw(rt, "steps") {
			p := rapid.SampledFrom(projects).Draw(rt, "project")
			m := rapid.SampledFrom(machines).Draw(rt, "machine")
			_ = s.Owner(t.Context(), "project", p)
			switch rapid.IntRange(0, 4).Draw(rt, "step") {
			case 0:
				if gone[p] {
					continue
				}
				if err := s.SetProjectHome(t.Context(), p, m); err != nil {
					rt.Fatalf("project home: %v", err)
				}
				home[p] = m
			case 1:
				if gone[p] {
					continue
				}
				if err := s.Tombstone(t.Context(), p, p, home[p], nil); err != nil {
					rt.Fatalf("tombstone: %v", err)
				}
				s.Forget(t.Context(), p)
				gone[p], home[p] = true, ""
			default:
				s.heard(t.Context(), m, &pb.Project{Id: p, Name: p})
				if home[p] == "" && !gone[p] {
					home[p] = m
				}
			}
			for _, q := range projects {
				if got := s.Owner(t.Context(), "project", q); got != home[q] {
					rt.Fatalf("%s is on %q, want %q (homes %v, deleted %v)", q, got, home[q], home, gone)
				}
			}
		}
	})
}
