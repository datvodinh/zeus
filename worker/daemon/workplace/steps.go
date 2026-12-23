package workplace

import (
	"fmt"
	"sync"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

// Steps makes a step for the thread's list of each tool call that is over, once.
type Steps struct {
	mu   sync.Mutex
	seen map[string]bool
}

// Of is the step of an event, or nil. Computer tools make theirs when they act.
func (s *Steps) Of(ev *pb.StreamEvent) *pb.StreamEvent {
	tc := ev.GetToolCall()
	if tc == nil || (tc.Status != "completed" && tc.Status != "failed") || tc.Tool.GetCategory() == "computer" || tc.Tool.GetTitle() == "" {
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
	status := "done"
	if tc.Status == "failed" {
		status = "failed"
	}
	return stepEvent(&pb.Step{Kind: "tool", Label: tc.Tool.GetTitle(), Detail: tc.Tool.GetNative(), Status: status})
}

// stepEvent records a step now; the broker numbers it and keeps its screenshot.
func stepEvent(st *pb.Step) *pb.StreamEvent {
	st.AtMs = time.Now().UnixMilli()
	return &pb.StreamEvent{TsMs: st.AtMs, Body: &pb.StreamEvent_Step{Step: st}}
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
