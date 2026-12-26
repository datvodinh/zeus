package keeper

import (
	"context"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"example.com/app/shared/common/mcpstdio"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/doors"
)

func calls(id, name, status string) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Status: status, Tool: &pb.ToolInfo{Native: name}}}}
}

// A coordinator's call can be faster than the word of its harness that it makes it, and waits for that: its own word, by
// whatever name the harness has for the tool. It does not wait for ever, since a harness may never say it.
func TestACallWaitsForItsStep(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		what string
		said []*pb.StreamEvent
		took time.Duration
	}{
		{"said before", []*pb.StreamEvent{calls("t:1", "mcp__coordinator__fleet", "in_progress")}, 0},
		{"never said", nil, stepWait},
		{"another tool", []*pb.StreamEvent{calls("t:1", "usage", "in_progress")}, stepWait},
		{"a step that is over", []*pb.StreamEvent{calls("t:1", "fleet", "completed"), calls("t:2", "fleet", "failed")}, stepWait},
	} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				p := ofCoordinator()
				for _, ev := range c.said {
					p.steps.hear(ev)
				}
				began := time.Now()
				p.step(t.Context(), "fleet")
				if took := time.Since(began); took != c.took {
					t.Errorf("it waits %v, not %v", took, c.took)
				}
			})
		})
	}
	t.Run("each has its own, said while they wait", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			p := ofCoordinator()
			began, went := time.Now(), make(chan time.Duration, 2)
			for range 2 {
				go func() { p.step(t.Context(), "fleet"); went <- time.Since(began) }()
			}
			for _, ev := range []*pb.StreamEvent{calls("t:1", "fleet", "in_progress"), calls("t:1", "fleet", "in_progress"), calls("t:2", "fleet", "in_progress")} {
				time.Sleep(time.Second)
				p.k.mu.Lock()
				p.steps.hear(ev)
				p.k.mu.Unlock()
			}
			if one, two := <-went, <-went; one != time.Second || two != 3*time.Second {
				t.Errorf("they go on after %v and %v", one, two)
			}
		})
	})
	t.Run("until its program is gone", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			began := time.Now()
			ofCoordinator().step(ctx, "fleet")
			if took := time.Since(began); took != time.Second {
				t.Errorf("it waits %v", took)
			}
		})
	})
}

func ofCoordinator() *program {
	only := &doors.Server{Tools: []mcpstdio.Tool{{Name: "fleet"}, {Name: "usage"}}}
	return &program{k: &keeper{log: slog.New(slog.DiscardHandler)}, steps: newSteps(only)}
}
