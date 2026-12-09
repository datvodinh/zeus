package memory

import (
	"context"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
)

func TestWriteRefusesWorkspaceScope(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	out, err := s.Write(context.Background(), "p1", map[string]any{"scope": " workspace ", "kind": "fact", "subject": "s", "text": "x"})
	wantCode(t, err, "bad_request")
	if out != nil || !strings.Contains(err.Error(), "a project's own") {
		t.Errorf("out = %v, err = %v", out, err)
	}
}

func TestProposeRefusalsBeforeAnythingIsStored(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"a commitment", map[string]any{"kind": "commitment", "subject": "s", "text": "x"}, "commitments are the coordinator's"},
		{"an unknown kind", map[string]any{"kind": "note", "subject": "s", "text": "x"}, "kind is one of"},
		{"no subject", map[string]any{"text": "x"}, "subject is 1 to 80"},
		{"no text", map[string]any{"subject": "s"}, "text is empty"},
		{"a secret", map[string]any{"subject": "s", "text": "sk-ant-api03-abcdEFGH"}, "looks like a secret"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := newService(newHost())
			run := store.Run{ID: "run_refused_" + c.name}
			out, err := s.Propose(context.Background(), run, store.Thread{ID: "thr_1", ProjectID: "p1"}, c.args)
			wantCode(t, err, "bad_request")
			if out != nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("out = %v, err = %v, want it to say %q", out, err, c.want)
			}
			if got := s.TakeProposals(run.ID); len(got) != 0 {
				t.Errorf("a refused proposal was counted: %q", got)
			}
		})
	}
}

func TestProposeStopsAtThreeProposalsATurn(t *testing.T) {
	t.Parallel()
	s := newService(newHost())
	run := store.Run{ID: "run_full_" + t.Name()}
	memProposals.Store(run.ID, &runProposals{ids: []string{"mem_a", "mem_b", "mem_c"}})
	t.Cleanup(func() { memProposals.Delete(run.ID) })
	_, err := s.Propose(context.Background(), run, store.Thread{ID: "thr_1", ProjectID: "p1"}, map[string]any{"subject": "s", "text": "x"})
	wantCode(t, err, "bad_request")
	if !strings.Contains(err.Error(), "at most 3 proposals per turn") {
		t.Errorf("error = %v", err)
	}
}
