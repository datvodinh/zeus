package gateway

import (
	"context"
	"slices"

	"example.com/app/shared/computers"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// A daemon's own words, kept in memory and shown as they are: bounded so one cannot fill the broker or a page.
const (
	maxSetupItems = 8
	maxSetupText  = 400
)

func checkedSetup(items []*pb.SetupItem) []*pb.SetupItem {
	var out []*pb.SetupItem
	for _, it := range items {
		if len(out) == maxSetupItems {
			break
		}
		if it.GetKey() == "" {
			continue
		}
		out = append(out, &pb.SetupItem{Key: clip(it.Key, 32), Title: clip(it.Title, maxSetupText), Text: clip(it.Text, maxSetupText), Command: clip(it.Command, maxSetupText)})
	}
	return out
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// setup keeps the Finish setup list a heartbeat carries and tells the apps when it changed. A heartbeat carries one
// only when it changed on the computer, and hello carries the first.
func (s *Daemons) setup(ctx context.Context, d *computers.Machine, said *pb.MachineSetup) {
	if said == nil || !d.SetSetup(checkedSetup(said.Items)) {
		return
	}
	m, err := s.q.GetMachine(ctx, d.ID)
	if err != nil {
		return
	}
	s.host.Emit(ctx, eventlog.FleetStream, &pb.StreamEvent{Id: "machine:" + d.ID, Kind: "computer.updated", Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: s.host.MachineView(ctx, m)}}})
}

// checkedCodecs keeps the codecs a daemon names that the media process sends.
// snapshotsWhy is why a daemon says it cannot take pictures of its screen, empty when it can or does not say.
func snapshotsWhy(s *pb.ScreenSnapshots) string {
	if s.GetState() != "unavailable" {
		return ""
	}
	if r := s.GetReason(); slices.Contains([]string{"platform", "display", "wayland", "permission"}, r) {
		return r
	}
	return "platform"
}

func checkedCodecs(cs []string) []string {
	var out []string
	for _, c := range cs {
		if (c == "h264" || c == "hevc") && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}
