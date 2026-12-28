package fleet

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

const maxDescription = 500

// checkedDescription is a description trimmed, or an error when it is too long.
func checkedDescription(s string) (string, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxDescription {
		return "", wire.Errf("bad_request", "a description is at most %d characters", maxDescription)
	}
	return s, nil
}

// Describe sets what you wrote about a computer. It does not change where work goes: it is for you, and for the
// coordinator to read.
func (s *Machines) Describe(ctx context.Context, who, id, description string) error {
	m, err := s.q.GetMachine(ctx, id)
	if err != nil {
		return wire.Missing(err, "no such machine")
	}
	if description, err = checkedDescription(description); err != nil {
		return err
	}
	patch, _ := json.Marshal(map[string]string{"description": description})
	b, err := s.q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: id, Patch: patch})
	if err != nil {
		return err
	}
	s.host.Audit(ctx, who, "machine.describe", map[string]string{"machine": id, "description": description})
	m.Facts = b
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.View(ctx, m)}}})
	return nil
}
