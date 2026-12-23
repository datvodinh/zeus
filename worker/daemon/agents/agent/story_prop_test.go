package agent

import (
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// happens tells a story, and tells it again line by line when something is wrong with it.
func happens(t *rapid.T, s *story) *world {
	w, err := s.tell(nil)
	if err != nil {
		var trace []string
		_, _ = s.tell(&trace)
		if n := len(trace); n > 200 {
			trace = slices.Concat(trace[:120], []string{"..."}, trace[n-80:])
		}
		t.Fatalf("%v\n%s", err, strings.Join(trace, "\n"))
	}
	return w
}

// Whatever breaks in between, and whenever, every message is answered once and in order, each step that takes is done
// once, and a program that is given a turn has heard of everything that happened before.
func TestEveryMessageIsAnsweredOnce(t *testing.T) {
	stories := drawStory(60)
	rapid.Check(t, func(t *rapid.T) { happens(t, stories.Draw(t, "story")) })
}
