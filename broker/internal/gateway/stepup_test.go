package gateway

import (
	"context"
	"slices"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

// Approving a computer needs a session that confirmed with its passkey, and is refused before any part of the
// decision (its role, its agents) is made. Removing a computer and changing an approved one never ask.
func TestApprovingAComputerAsksForStepUpFirst(t *testing.T) {
	t.Parallel()
	yes := true
	refused := []*pb.MachineDecide{
		{Decision: "approve"},
		{Decision: "approve", Role: "coordinator", Harnesses: []string{"codex"}, HostScripts: &yes},
	}
	for _, md := range refused {
		r := newRig(t)
		r.host.notStepped = true
		_, err := r.as(ada).handle(context.Background(), decide(md))
		if we := wantCode(t, err, "forbidden"); we.Reason != "passkey" || we.Message != "Confirm with your passkey to approve a new computer" {
			t.Fatalf("%v: refused with %+v", md, we)
		}
		if got := r.host.all(); len(got) != 0 {
			t.Fatalf("%v: a refused approval still did %q", md, got)
		}
	}
	for _, md := range []*pb.MachineDecide{{Decision: "revoke"}, {Decision: "update", Role: "worker"}} {
		r := newRig(t)
		r.host.notStepped = true
		if _, err := r.as(ada).handle(context.Background(), decide(md)); err != nil {
			t.Fatalf("%s asked for step-up: %v", md.Decision, err)
		}
	}
	r := newRig(t)
	if _, err := r.as(ada).handle(context.Background(), decide(&pb.MachineDecide{Decision: "approve"})); err != nil {
		t.Fatalf("approving after step-up: %v", err)
	}
	if got := r.host.all(); !slices.Equal(got, []string{"DecideMachine u_ada m_1 approve"}) {
		t.Fatalf("host calls = %q", got)
	}
}
