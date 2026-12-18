package threads

import (
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
)

func TestTitleOfIsAGoalsFirstSentenceCutTo60Characters(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("w", 80)
	cases := []struct{ name, goal, want string }{
		{"one sentence", "Fix the login page", "Fix the login page"},
		{"first sentence", "Fix the login. Then deploy.", "Fix the login"},
		{"first line", "Fix the login\nand more", "Fix the login"},
		{"a leading dot is not a sentence end", ".env is missing", ".env is missing"},
		{"long", long, strings.Repeat("w", 60)},
		{"long first sentence", long + ". Next", strings.Repeat("w", 60)},
		{"a long one in Vietnamese keeps whole letters", strings.Repeat("ữ", 80), strings.Repeat("ữ", 60)},
		{"empty", "", ""},
	}
	for _, c := range cases {
		if got := TitleOf(c.goal); got != c.want {
			t.Errorf("%s: TitleOf = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestOnlyAThreadThatIsNeitherFinishedNorPausedTakesACorrection(t *testing.T) {
	t.Parallel()
	for state, want := range map[string]bool{"working": true, "needs_you": true, "review_ready": true, "paused": false, "done": false, "failed": false} {
		if got := Listening(store.Thread{State: state}); got != want {
			t.Errorf("a %s thread: Listening = %v, want %v", state, got, want)
		}
	}
}
