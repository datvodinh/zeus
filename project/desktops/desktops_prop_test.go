package desktops

import (
	"context"
	"slices"
	"sync"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/common/who"
	pb "example.com/app/shared/gen/protocolv1"
)

// lastHostState is the state the last desktop.changed for host:m1 told the apps, or "" when none was sent.
func (h *fakeHost) lastHostState() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, e := range slices.Backward(h.events) {
		if c := e.ev.GetDesktopChanged(); c != nil && c.Desktop.Id == "host:m1" {
			return c.Desktop.State
		}
	}
	return ""
}

// storedState is where the broker holds host:m1 to stand.
func (s *Service) storedState() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := s.desks["host:m1"]; d != nil && d.State != "" {
		return d.State
	}
	return "off"
}

// Rule: the last desktop.changed an app gets for a real screen says where the broker holds it to stand. However a
// person's opens, the daemon's reports and the computer going away interleave, even when the daemon says "ready"
// before Open has finished, no app is left showing "booting" for a screen that is up.
func TestTheLastDesktopEventIsWhereTheDeskStands(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		r := newRig(Config{})
		ctx := context.Background()
		report := func(state string) {
			r.s.Report(ctx, r.m, &pb.Desktop{Id: "host:m1", Kind: "host", Standing: true, State: state, Width: 1440, Height: 900})
		}
		answer := rapid.SampledFrom([]string{"", "ready", "off"}).Draw(t, "daemon answers an open with")
		if answer != "" {
			r.link.onPush = func(ev *pb.Event) {
				if ev.GetDesktopOpen() != nil {
					report(answer)
				}
			}
		}
		steps := rapid.IntRange(1, 12).Draw(t, "steps")
		for range steps {
			var wg sync.WaitGroup
			n := rapid.IntRange(1, 3).Draw(t, "at once")
			for range n {
				var do func()
				switch rapid.IntRange(0, 3).Draw(t, "what") {
				case 0, 1:
					do = func() { _, _ = r.s.Open(ctx, who.Identity{UserID: "u1"}, "m1", "host") }
				case 2:
					state := rapid.SampledFrom([]string{"booting", "ready", "off"}).Draw(t, "reported")
					do = func() { report(state) }
				default:
					do = func() { r.s.MachineGone(ctx, "m1") }
				}
				wg.Go(do)
			}
			wg.Wait()
			if got, want := r.h.lastHostState(), r.s.storedState(); got != "" && got != want {
				t.Fatalf("apps were last told %q, the broker holds %q", got, want)
			}
		}
	})
}
