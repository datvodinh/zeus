package fleet

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/eventlog"
)

const (
	maxDescription = 500
	maxLabels      = 20
	maxLabel       = 64
)

// checkedDescription is a description trimmed, or an error when it is too long.
func checkedDescription(s string) (string, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxDescription {
		return "", wire.Errf("bad_request", "a description is at most %d characters", maxDescription)
	}
	return s, nil
}

// checkedLabels keeps each "key=value" label once, trimmed, in the order given.
func checkedLabels(in []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, l := range in {
		l = strings.TrimSpace(l)
		if l == "" || seen[l] {
			continue
		}
		key, _, ok := strings.Cut(l, "=")
		if !ok || strings.TrimSpace(key) == "" || strings.ContainsAny(l, "\n\r\t") {
			return nil, wire.Errf("bad_request", "a label is key=value on one line")
		}
		if utf8.RuneCountInString(l) > maxLabel {
			return nil, wire.Errf("bad_request", "a label is at most %d characters", maxLabel)
		}
		seen[l] = true
		out = append(out, l)
	}
	if len(out) > maxLabels {
		return nil, wire.Errf("bad_request", "a computer has at most %d labels", maxLabels)
	}
	return out, nil
}

// Describe sets what you wrote about a computer: its description and its labels. Nil leaves one as it is. Neither
// changes where work goes: they are for you, and for the coordinator to read.
func (s *Machines) Describe(ctx context.Context, who, id string, description *string, labels *pb.MachineLabels) error {
	m, err := s.q.GetMachine(ctx, id)
	if err != nil {
		return wire.Errf("not_found", "no such machine")
	}
	f := computers.FactsOf(m)
	if description != nil {
		if f.Description, err = checkedDescription(*description); err != nil {
			return err
		}
	}
	if labels != nil {
		if f.Labels, err = checkedLabels(labels.Labels); err != nil {
			return err
		}
	}
	// Only what you wrote is written: a report from the computer at the same moment keeps its own keys.
	patch, _ := json.Marshal(map[string]any{"description": f.Description, "labels": f.Labels})
	b, err := s.q.MergeMachineFacts(ctx, store.MergeMachineFactsParams{ID: id, Patch: patch})
	if err != nil {
		return err
	}
	s.host.Audit(ctx, who, "machine.describe", map[string]any{"machine": id, "description": f.Description, "labels": f.Labels})
	m.Facts = b
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + id, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.View(ctx, m)}}})
	return nil
}
