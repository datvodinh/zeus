package homes

import (
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: a node's result for a thread of a project on its computer went to the broker's own side and the call hung.
// Property: whatever the project side of any computer sends another to answer by its id, the answer's owner is the
// computer that sent it.
func TestAnAnswerFindsTheComputerThatAsked(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	homes := []*far{connect(t, s, "home-a"), connect(t, s, "home-b")}
	connect(t, s, "worker")
	asks := map[string]func(id string) *pb.Event{
		"run": func(id string) *pb.Event {
			return &pb.Event{Kind: &pb.Event_RunAssigned{RunAssigned: &pb.RunAssigned{Run: &pb.Run{Id: id}}}}
		},
		"wake": func(id string) *pb.Event { return &pb.Event{Kind: &pb.Event_Wake{Wake: &pb.Wake{Id: id}}} },
		"diff": func(id string) *pb.Event { return &pb.Event{Kind: &pb.Event_DiffGet{DiffGet: &pb.DiffGet{Id: id}}} },
		"capability": func(id string) *pb.Event {
			return &pb.Event{Kind: &pb.Event_CapabilityRun{CapabilityRun: &pb.CapabilityRun{Call: id}}}
		},
	}
	kinds := []string{"run", "wake", "diff", "capability"}
	rapid.Check(t, func(rt *rapid.T) {
		kind := rapid.SampledFrom(kinds).Draw(rt, "kind")
		id := rapid.StringMatching(`[a-z]{1,3}_[a-z0-9]{1,12}`).Draw(rt, "id")
		from := rapid.SampledFrom(homes).Draw(rt, "from")
		body := marshal(t, asks[kind](id))
		if _, err := from.tun.Call(t.Context(), &pb.HostFrame{Kind: tunnel.KindMachineEvent, Machine: "worker", Body: body}); err != nil {
			rt.Fatalf("send: %v", err)
		}
		if got := s.Owner(t.Context(), kind, id); got != from.d.ID {
			rt.Fatalf("the answer to %s %s goes to %q, want %q", kind, id, got, from.d.ID)
		}
	})
}
