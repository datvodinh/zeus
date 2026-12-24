package gateway

import (
	"context"
	"encoding/json"
	"slices"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/modelkeys"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// signIns keeps which agents a computer says are signed in on it, when that differs from what is stored. It is all
// the broker ever has of a sign-in: the token or key stays on the computer. A computer says one for each agent it
// has, so an agent installed or removed while it is connected shows too.
func (s *Daemons) signIns(ctx context.Context, d *computers.Machine, said *pb.MachineSignIns) {
	if said == nil {
		return
	}
	m, err := s.q.GetMachine(ctx, d.ID)
	if err != nil {
		return
	}
	f := computers.FactsOf(m)
	now := computers.CheckedSignIns(said.SignIns)
	if proto.Equal(&pb.MachineSignIns{SignIns: f.SignIns}, &pb.MachineSignIns{SignIns: now}) {
		return
	}
	patch, _ := json.Marshal(map[string]any{"signIns": now, "harnesses": harnessesWith(f.Harnesses, now)})
	b, err := s.q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: d.ID, Patch: patch})
	if err != nil {
		s.logger.Error("sign-ins", "err", err)
		return
	}
	m.Facts = b
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + d.ID, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.host.MachineView(ctx, m)}}})
	// The computers that hold projects place with it at once, and a thread that waited for a worker with a key or a
	// sign-in is placed again.
	go func() {
		bg := context.WithoutCancel(ctx)
		s.Homes.Sync(bg)
		s.host.ReplacePaused(bg)
	}()
}

func harnessesWith(has []string, now []*pb.MachineSignIn) []string {
	signs := func(h string) bool { _, ok := modelkeys.ByHarness[h]; return ok }
	out := slices.DeleteFunc(slices.Clone(has), signs)
	for _, s := range now {
		if signs(s.Harness) {
			out = append(out, s.Harness)
		}
	}
	slices.Sort(out)
	return out
}
