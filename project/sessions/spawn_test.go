package sessions

import (
	"context"
	"testing"

	"example.com/app/shared/db/gen/store"
)

func TestSpawnToolRefusesAnEmptyGoal(t *testing.T) {
	t.Parallel()
	parent := store.Thread{ID: "th_1", ProjectID: "p_1"}
	for name, args := range map[string]map[string]any{
		"missing":      {},
		"blank":        {"goal": "  \n"},
		"not a string": {"goal": 12.0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			host := &fakeHost{}
			out, err := newTestService(host).Tool(context.Background(), store.Run{}, parent, "sessions_spawn", args)
			if err == nil || out != "" {
				t.Fatalf("spawn = %q, %v, want a refusal", out, err)
			}
			if code := codeOf(t, err); code != "bad_request" {
				t.Fatalf("code = %q, want bad_request", code)
			}
			if len(host.wakes) != 0 {
				t.Fatal("a refused spawn woke the coordinator")
			}
		})
	}
}
