package workplace

import (
	"fmt"
	"sync"

	"example.com/app/project/steps"
	pb "example.com/app/shared/gen/protocolv1"
)

// Steps makes a step for the thread's list of each tool call that is over, once.
type Steps struct {
	mu   sync.Mutex
	seen map[string]bool
}

// Of is the step of an event, or nil.
func (s *Steps) Of(ev *pb.StreamEvent) *pb.StreamEvent {
	st := steps.Of(ev)
	if st == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seen == nil {
		s.seen = map[string]bool{}
	}
	if s.seen[ev.Id] && ev.Id != "" {
		return nil
	}
	s.seen[ev.Id] = true
	return st
}

// stepLabel words a computer action as a short verb and object.
func stepLabel(action, button, text, keys string, x, y int, dy float64) string {
	switch action {
	case "screenshot":
		return "Look at the screen"
	case "click":
		verb := map[string]string{"right": "Right-click", "double": "Double-click"}[button]
		if verb == "" {
			verb = "Click"
		}
		return fmt.Sprintf("%s (%d, %d)", verb, x, y)
	case "type":
		if r := []rune(text); len(r) > 40 {
			text = string(r[:40]) + "…"
		}
		return "Type “" + text + "”"
	case "key":
		return "Press " + keys
	case "scroll":
		if dy < 0 {
			return "Scroll up"
		}
		return "Scroll down"
	}
	return action
}
