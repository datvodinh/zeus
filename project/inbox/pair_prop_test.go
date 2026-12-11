//go:build integration

package inbox

import (
	"context"
	"fmt"
	"testing"
	"time"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

// Bug H3 (security-hardening): a stolen session cookie approved its own computer, since a pair card asked for no
// step-up. Property: whatever the order of answers and step-ups, a computer is approved only by an allow from a
// stepped-up session, and a refused allow leaves its card pending.
func TestNoComputerIsApprovedWithoutStepUp(t *testing.T) {
	k := newStack(t, Config{})
	n := 0
	rapid.Check(t, func(rt *rapid.T) {
		n++
		id, machine := fmt.Sprintf("ap_p%d", n), fmt.Sprintf("m_p%d", n)
		k.card(t, &pb.Approval{Id: id, Action: "pair", Machine: machine}, "pair|"+machine, time.Now().Add(time.Hour))
		for range rapid.IntRange(1, 4).Draw(rt, "answers") {
			stepped := rapid.Bool().Draw(rt, "stepped")
			decision := rapid.SampledFrom([]string{"allow", "deny"}).Draw(rt, "decision")
			k.h.mu.Lock()
			k.h.notStepped = !stepped
			before := len(k.h.calls)
			k.h.mu.Unlock()
			status := k.approval(t, id).Status
			err := k.s.Resolve(context.Background(), ada, &pb.ApprovalResolve{Id: id, Decision: decision, Scope: "once"})
			k.h.mu.Lock()
			var approved bool
			for _, c := range k.h.calls[before:] {
				approved = approved || (c.name == "decide_machine" && c.a == machine && c.b == "approve")
			}
			k.h.mu.Unlock()
			if approved && (!stepped || decision != "allow") {
				rt.Fatalf("%s approved by %s, stepped up %v", machine, decision, stepped)
			}
			if status == "pending" && decision == "allow" && !stepped {
				if err == nil || k.approval(t, id).Status != "pending" {
					rt.Fatalf("an allow without step-up: %v, card %s", err, k.approval(t, id).Status)
				}
			}
		}
	})
}
