package desktops

import (
	"context"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

// Rule: a person only watches an agent's desktop (remote-desktop D2). Taking over an agent's sandbox was removed, so
// however control and input messages for run: and sandbox: desktops are ordered, nobody drives one and no input for
// one reaches a computer.
func TestNoPersonDrivesAnAgentDesktop(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		r := newRig(Config{HandBack: time.Hour})
		r.auth.ok = rapid.Bool().Draw(t, "stepped up")
		ctx := context.Background()
		keys := []string{"run:r1", "sandbox:m1", "run:nope"}
		viewers := []*fakeViewer{{id: "a"}, {id: "b"}}
		steps := rapid.IntRange(1, 30).Draw(t, "steps")
		for range steps {
			key := rapid.SampledFrom(keys).Draw(t, "key")
			v := rapid.SampledFrom(viewers).Draw(t, "viewer")
			run, desktop := "", key
			if rapid.Bool().Draw(t, "by run") {
				if id, ok := strings.CutPrefix(key, "run:"); ok {
					run, desktop = id, ""
				}
			}
			switch rapid.IntRange(0, 3).Draw(t, "kind") {
			case 0:
				_ = r.s.Control(ctx, v, &pb.ScreenControl{Run: run, Desktop: desktop, TakeOver: true})
			case 1:
				_ = r.s.Control(ctx, v, &pb.ScreenControl{Run: run, Desktop: desktop, Background: true})
			case 2:
				_ = r.s.Control(ctx, v, &pb.ScreenControl{Run: run, Desktop: desktop})
			default:
				_ = r.s.Input(ctx, v, &pb.ScreenInput{Run: run, Desktop: desktop, Action: "click"})
			}
			for _, k := range keys {
				if r.s.Driving(k) {
					t.Fatalf("a person drives %s", k)
				}
			}
		}
		if got := r.link.inputs(); len(got) != 0 {
			t.Fatalf("the computer was sent %v for an agent's desktop", got)
		}
	})
}
