package broker

import (
	"context"
	"encoding/json"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/fleet"
)

// pairHost is what fleet's pairing needs from the broker.
type pairHost struct{ s *Server }

func (h pairHost) RequestPair(ctx context.Context, m store.Machine) { h.s.inbox.RequestPair(ctx, m) }

func (h pairHost) Facts(role string, f *pb.Machine) []byte {
	b, _ := json.Marshal(machineFacts{Apps: f.Apps, Harnesses: f.Harnesses, Repos: f.Repos, Sandbox: f.Sandbox, Desktops: f.GetScreen().GetSandbox(),
		HostScreen: f.GetScreen().GetHost(), Commands: fleet.CheckedCommands(role, f.Commands)})
	return b
}
