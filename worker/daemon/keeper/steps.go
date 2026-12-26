package keeper

import (
	"cmp"
	"context"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/utils/toolname"
)

// stepWait is how long a call waits for its step.
const stepWait = 10 * time.Second

// steps are the calls of our tools that a harness has said it makes and that did not come yet. A call has a way of its
// own and can overtake what was said before it, so it waits until the harness has said it: a person reads the words of a
// coordinator and what its calls post in one chat. The keeper's lock is for them.
type steps struct {
	tools []string
	known map[string]bool // by id: a harness can say one more than once
	open  map[string]int  // by tool
	more  chan struct{}   // closed when there is one more
}

func newSteps(only *doors.Server) *steps {
	if only == nil {
		return nil
	}
	s := &steps{known: map[string]bool{}, open: map[string]int{}, more: make(chan struct{})}
	for _, t := range only.Tools {
		s.tools = append(s.tools, t.Name)
	}
	return s
}

// hear notes the start of a call.
func (s *steps) hear(ev *pb.StreamEvent) {
	c := ev.GetToolCall()
	if s == nil || c == nil || c.Status == "completed" || c.Status == "failed" || s.known[ev.Id] {
		return
	}
	tool := cmp.Or(toolname.In(c.GetTool().GetNative(), s.tools), toolname.In(c.GetTool().GetTitle(), s.tools))
	if tool == "" {
		return
	}
	s.known[ev.Id] = ev.Id != ""
	s.open[tool]++
	close(s.more)
	s.more = make(chan struct{})
}

// step waits until the harness has said a call of this tool that no other one was.
func (p *program) step(ctx context.Context, tool string) {
	if p.steps == nil {
		return
	}
	late := time.NewTimer(stepWait)
	defer late.Stop()
	for {
		p.k.mu.Lock()
		there, more := p.steps.open[tool] > 0, p.steps.more
		if there {
			p.steps.open[tool]--
		}
		p.k.mu.Unlock()
		if there {
			return
		}
		select {
		case <-more:
		case <-ctx.Done():
			return
		case <-late.C:
			p.k.log.Warn("a call goes on that its harness has not said", "tool", tool)
			return
		}
	}
}
