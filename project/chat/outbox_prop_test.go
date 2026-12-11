//go:build integration

package chat

import (
	"context"
	"slices"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/seam"
)

// Bug H12 (project-host-resilience): a message to a project whose computer was away was refused. Property: whatever
// the order of messages, passes, computers leaving and returning and restarts, each message arrives at most once, a
// project gets them in the order written, and once every computer is back and a pass ran, all arrived.
func TestTheOutboxDeliversOnceInOrder(t *testing.T) {
	ctx := context.Background()
	pool, h := outboxWorld(t)
	to := []string{"p2", "p3"}
	rapid.Check(t, func(rt *rapid.T) {
		if _, err := pool.Exec(ctx, `DELETE FROM project_outbox`); err != nil {
			rt.Fatal(err)
		}
		h.mu.Lock()
		h.sent, h.away = nil, map[string]bool{}
		h.mu.Unlock()
		s := dbCoordinator(pool, h)
		written := map[string][]string{}
		n := 0
		for range rapid.IntRange(0, 30).Draw(rt, "steps") {
			p := rapid.SampledFrom(to).Draw(rt, "project")
			switch rapid.SampledFrom([]string{"write", "write", "away", "back", "pass", "restart"}).Draw(rt, "step") {
			case "write":
				n++
				text := p + "#" + string(rune('a'+n%26)) + string(rune('0'+n/26))
				if _, err := s.toProject(ctx, seam.ProjectMessage{From: "p1", To: p, Text: text}); err != nil {
					rt.Fatal(err)
				}
				written[p] = append(written[p], text)
			case "away":
				h.setAway(p, true)
			case "back":
				h.setAway(p, false)
			case "pass":
				s.SendOutbox(ctx, time.Now())
			case "restart":
				s = dbCoordinator(pool, h)
			}
			check(rt, h, written, false)
		}
		for _, p := range to {
			h.setAway(p, false)
		}
		s.SendOutbox(ctx, time.Now())
		check(rt, h, written, true)
	})
}

// check says each project got a prefix of what was written to it, in order and once; with all, every message.
func check(rt *rapid.T, h *fakeHost, written map[string][]string, all bool) {
	got := map[string][]string{}
	h.mu.Lock()
	for _, m := range h.sent {
		got[m.To] = append(got[m.To], m.Text)
	}
	h.mu.Unlock()
	for p, want := range written {
		if len(got[p]) > len(want) || !slices.Equal(got[p], want[:len(got[p])]) {
			rt.Fatalf("%s got %v, written %v", p, got[p], want)
		}
		if all && len(got[p]) != len(want) {
			rt.Fatalf("after every computer came back and a pass, %s got %v of %v", p, got[p], want)
		}
	}
}
