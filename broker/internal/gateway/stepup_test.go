package gateway

import (
	"context"
	"slices"
	"testing"

	"example.com/app/broker/pkg/auth"
	"example.com/app/project/desktops"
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

// Deleting a project cannot be undone: without a step-up in the last two minutes it is refused before the project
// side hears of it.
func TestDeletingAProjectAsksForStepUpFirst(t *testing.T) {
	t.Parallel()
	del := &pb.Request{Method: "project.delete", Params: &pb.Request_ProjectDelete{ProjectDelete: &pb.ProjectDelete{Id: "p1"}}}
	r := newRig(t)
	r.host.notStepped = true
	_, err := r.as(ada).handle(context.Background(), del)
	if we := wantCode(t, err, "forbidden"); we.Reason != "passkey" || we.Message != "Confirm with your passkey to delete this project" {
		t.Fatalf("refused with %+v", we)
	}
	if got := r.project.all(); len(got) != 0 {
		t.Fatalf("the project side heard %q", got)
	}
	r = newRig(t)
	r.project.request = func(_ auth.Identity, _ desktops.Viewer, _ *pb.Request) (*pb.Response, bool, error) {
		return &pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}}, true, nil
	}
	if _, err := r.as(ada).handle(context.Background(), del); err != nil {
		t.Fatalf("deleting after step-up: %v", err)
	}
	if got := r.project.all(); !slices.Equal(got, []string{"Request project.delete"}) {
		t.Fatalf("the project side heard %q", got)
	}
}
