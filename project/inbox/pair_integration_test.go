//go:build integration

package inbox

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// Approving a pair card needs a session that confirmed with its passkey: refused, the card stays pending and no
// computer is approved; denying never asks; once stepped up the same approval goes through.
func TestResolvePairNeedsStepUp(t *testing.T) {
	t.Parallel()
	k := newStack(t, Config{})
	ctx := context.Background()
	far := time.Now().Add(time.Hour)
	k.card(t, &pb.Approval{Id: "ap_pair", Action: "pair", Machine: "m1"}, "pair|m1", far)
	k.card(t, &pb.Approval{Id: "ap_deny", Action: "pair", Machine: "m2"}, "pair|m2", far)
	k.card(t, &pb.Approval{Id: "ap_shell", Action: "shell", Detail: "ls"}, "shell|ls*", far)
	k.h.notStepped = true

	err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: "ap_pair", Decision: "allow", Scope: "once"})
	var we *wire.Error
	if !errors.As(err, &we) || we.Code != "forbidden" || we.Reason != "passkey" || we.Message != "Confirm with your passkey to approve a new computer" {
		t.Fatalf("approving without step-up: %v, want forbidden with reason passkey", err)
	}
	if got := k.approval(t, "ap_pair").Status; got != "pending" {
		t.Fatalf("the refused card is %s, want pending", got)
	}
	if c := k.h.called("decide_machine"); len(c) != 0 {
		t.Fatalf("a refused approval decided the computer: %v", c)
	}
	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: "ap_deny", Decision: "deny", Scope: "once"}); err != nil {
		t.Fatalf("denying a pair card asked for step-up: %v", err)
	}
	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: "ap_shell", Decision: "allow", Scope: "once"}); err != nil {
		t.Fatalf("allowing a command asked for step-up: %v", err)
	}

	k.h.mu.Lock()
	k.h.notStepped = false
	k.h.mu.Unlock()
	if err := k.s.Resolve(ctx, ada, &pb.ApprovalResolve{Id: "ap_pair", Decision: "allow", Scope: "once"}); err != nil {
		t.Fatalf("approving after step-up: %v", err)
	}
	got := map[string]string{}
	for _, c := range k.h.called("decide_machine") {
		got[c.a] = c.b
	}
	if got["m1"] != "approve" || got["m2"] != "revoke" || len(got) != 2 {
		t.Fatalf("machine decisions = %v", got)
	}
}
