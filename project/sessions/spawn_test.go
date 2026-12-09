package sessions

import (
	"context"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
)

func TestTitleOfIsAGoalsFirstSentenceCutTo60(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("w", 80)
	cases := []struct{ name, goal, want string }{
		{"one sentence", "Fix the login page", "Fix the login page"},
		{"first sentence", "Fix the login. Then deploy.", "Fix the login"},
		{"first line", "Fix the login\nand more", "Fix the login"},
		{"a leading dot is not a sentence end", ".env is missing", ".env is missing"},
		{"long", long, strings.Repeat("w", 60)},
		{"long first sentence", long + ". Next", strings.Repeat("w", 60)},
		{"empty", "", ""},
	}
	for _, c := range cases {
		if got := titleOf(c.goal); got != c.want {
			t.Errorf("%s: titleOf = %q, want %q", c.name, got, c.want)
		}
	}
}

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
