package threads

import (
	"context"
	"testing"

	"example.com/app/shared/db/gen/store"
)

func TestCheckPickRefusesAnAgentYouCannotPickAndAModelItDoesNotList(t *testing.T) {
	t.Parallel()
	models := fakeModels{"codex/gpt-5": true}
	cases := []struct {
		name, harness, model string
		code                 string
	}{
		{"nothing picked", "", "", ""},
		{"a model with no agent is left to placement", "", "anything", ""},
		{"an agent alone", "codex", "", ""},
		{"an agent and a model it lists", "codex", "gpt-5", ""},
		{"a model the agent does not list", "codex", "opus", "forbidden"},
		{"a model another agent lists", "claude-code", "gpt-5", "forbidden"},
		{"the computer-use agent is placed, never picked", "computer-use", "", "bad_request"},
		{"a script is placed, never picked", "script", "", "bad_request"},
		{"an unknown agent", "emacs", "", "bad_request"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := newTestHub(&fakeHost{}, models).CheckPick(context.Background(), c.harness, c.model)
			if c.code == "" {
				if err != nil {
					t.Fatalf("CheckPick = %v, want it allowed", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("CheckPick allowed %s/%s", c.harness, c.model)
			}
			if code := codeOf(t, err); code != c.code {
				t.Fatalf("code = %q, want %q", code, c.code)
			}
		})
	}
}

func TestEveryPickableAgentPassesCheckPick(t *testing.T) {
	t.Parallel()
	h := newTestHub(&fakeHost{}, fakeModels{})
	for _, harness := range Pickable {
		if err := h.CheckPick(context.Background(), harness, ""); err != nil {
			t.Errorf("CheckPick(%s) = %v", harness, err)
		}
	}
}

func TestSetAgentRefusesBeforeItChangesAnything(t *testing.T) {
	t.Parallel()
	models := fakeModels{"codex/gpt-5": true}
	cases := []struct {
		name           string
		t              store.Thread
		harness, model string
		code           string
	}{
		{"a script keeps its runner", store.Thread{ID: "th_1", Harness: "script", State: "working"}, "codex", "", "forbidden"},
		{"a computer-use thread keeps its agent", store.Thread{ID: "th_1", Harness: "computer-use", State: "working"}, "codex", "", "forbidden"},
		{"an agent you cannot pick", store.Thread{ID: "th_1", Harness: "claude-code", State: "working"}, "computer-use", "", "bad_request"},
		{"a model the new agent does not list", store.Thread{ID: "th_1", Harness: "claude-code", State: "working"}, "codex", "opus", "forbidden"},
		{"a resolved thread", store.Thread{ID: "th_1", Harness: "claude-code", State: "done"}, "codex", "gpt-5", "bad_request"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{}
			err := newTestHub(host, models).setAgent(context.Background(), c.t, c.harness, c.model, "you")
			if err == nil {
				t.Fatal("setAgent succeeded")
			}
			if code := codeOf(t, err); code != c.code {
				t.Fatalf("code = %q, want %q", code, c.code)
			}
			if n := host.emitCount(); n != 0 {
				t.Fatalf("a refused change emitted %d events", n)
			}
		})
	}
}
