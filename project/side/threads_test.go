package side

import (
	"context"
	"testing"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/seam"
)

func TestForgeReadsAThreadsRepositoryFromItsNeeds(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		`{"repo":"acme/app"}`:             "acme/app",
		`{"repo":"acme/app","env":"dev"}`: "acme/app",
		`{}`:                              "",
		``:                                "",
		`{"repo":`:                        "",
		`{"repo":7}`:                      "",
	}
	for needs, want := range cases {
		if got := (forgeHost{}).Repo(store.Thread{Needs: []byte(needs)}); got != want {
			t.Errorf("%s: got %q, want %q", needs, got, want)
		}
	}
}

func TestEnvOfAThreadIsDevUnlessItsNeedsSay(t *testing.T) {
	t.Parallel()
	cases := map[string]string{`{"env":"prod"}`: "prod", `{"env":"staging"}`: "staging", `{}`: "dev", ``: "dev", `{"env":`: "dev", `{"env":""}`: "dev"}
	for needs, want := range cases {
		th := store.Thread{Needs: []byte(needs)}
		if got := envOf(th); got != want {
			t.Errorf("%s: got %q, want %q", needs, got, want)
		}
		if got := (memoryHost{}).Env(th); got != want {
			t.Errorf("%s: memory reads %q, want %q", needs, got, want)
		}
		if got := (nodesHost{}).EnvOf(th); got != want {
			t.Errorf("%s: nodes read %q, want %q", needs, got, want)
		}
	}
}

func TestStepUpAnswerReachesTheForge(t *testing.T) {
	t.Parallel()
	for _, up := range []bool{true, false} {
		s, _ := unitSide(fakeDB{})
		s.stepUp = fakeStepUp(up)
		if got := (forgeHost{threadsHost{s}}).SteppedUp(context.Background(), ada); got != up {
			t.Errorf("stepped up %v read as %v", up, got)
		}
	}
}

func TestCoordinatorReachesTheControlSideForProjectsAndComputers(t *testing.T) {
	t.Parallel()
	s, c := unitSide(fakeDB{})
	c.projects = []seam.ProjectName{{ID: "p1", Name: "One"}}
	h := chatHost{hubHost{threadsHost{s}}}
	ps, err := h.Projects(context.Background())
	if err != nil || len(ps) != 1 || ps[0].ID != "p1" {
		t.Fatalf("projects: %v, %v", ps, err)
	}
	m := seam.ProjectMessage{From: "p1", To: "p2", Text: "hi"}
	if err := h.MessageProject(context.Background(), m); err != nil || len(c.sent) != 1 || c.sent[0] != m {
		t.Fatalf("message: %v, sent %v", err, c.sent)
	}
	if ms, err := h.Machines(context.Background()); err != nil || ms != nil {
		t.Fatalf("machines: %v, %v", ms, err)
	}
}

func TestMovingAProjectsHostTellsTheAppsAboutBothComputers(t *testing.T) {
	t.Parallel()
	s, c := unitSide(fakeDB{})
	(projectsHost{s}).HostMoved(context.Background(), "p1", "m_old", "m_new")
	if len(c.changed) != 1 || len(c.changed[0]) != 2 || c.changed[0][0] != "m_old" || c.changed[0][1] != "m_new" {
		t.Fatalf("computers sent again: %v, want the old and the new", c.changed)
	}
}
