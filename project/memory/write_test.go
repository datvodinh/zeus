package memory

import (
	"context"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
)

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
