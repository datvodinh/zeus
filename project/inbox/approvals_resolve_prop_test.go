//go:build integration

package inbox

import (
	"context"
	"fmt"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a message let through in the Inbox never reached its thread when the page left at once (CI run 48627210980).
// Property: for any card, answer and scope, once Resolve stores the decision every follow-up runs with a live
// context, however soon the caller's context ends.
func TestADecisionIsFollowedThroughWhenTheCallerLeaves(t *testing.T) {
	k := newStack(t, Config{})
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		action := rapid.SampledFrom([]string{"peer_message", "push_branch", "shell", "network", "schedule"}).Draw(rt, "action")
		decision := rapid.SampledFrom([]string{"allow", "deny"}).Draw(rt, "decision")
		scope := rapid.SampledFrom([]string{"once", "conversation", "always"}).Draw(rt, "scope")
		id := fmt.Sprintf("ap_%d", n)
		pattern := action + "|x"
		if action == "schedule" {
			pattern = "schedule:sch_" + id
		}
		k.card(t, &pb.Approval{Id: id, Project: "p1", Thread: "thr_1", Action: action, Detail: "x"}, pattern, time.Now().Add(time.Hour))
		ctx, cancel := context.WithCancel(context.Background())
		k.h.mu.Lock()
		k.h.dead = nil
		k.h.events = nil
		k.h.mu.Unlock()
		k.h.onAudit = cancel
		err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: id, Decision: decision, Scope: scope})
		k.h.onAudit = nil
		cancel()
		if err != nil {
			rt.Fatalf("Resolve: %v", err)
		}
		k.h.mu.Lock()
		dead := k.h.dead
		var resolved []string
		for _, e := range k.h.events {
			if e.ev.GetApprovalResolved() != nil {
				resolved = append(resolved, e.stream)
			}
		}
		k.h.mu.Unlock()
		if len(dead) > 0 {
			rt.Fatalf("%s %s %s: follow-ups ran with a canceled context: %v", action, decision, scope, dead)
		}
		if len(resolved) != 3 || resolved[0] != eventlog.InboxStream {
			rt.Fatalf("%s %s %s: approval.resolved went to %v, want the Inbox, the thread and the chat", action, decision, scope, resolved)
		}
		if action == "peer_message" && len(k.h.called("peer_decided")) == 0 {
			rt.Fatalf("a message card was decided with no follow-up")
		}
	})
}
