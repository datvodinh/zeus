package gateway

import (
	"context"
	"encoding/json"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/eventlog"
)

// signIns keeps which agents a computer says are signed in on it, when that differs from what is stored. It is all
// the broker ever has of a sign-in: the token or key stays on the computer.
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
	patch, _ := json.Marshal(map[string]any{"signIns": now})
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
