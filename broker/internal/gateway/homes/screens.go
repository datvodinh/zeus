package homes

import (
	"context"
	"encoding/json"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

// Run is a run a computer's records hold, with its thread: the broker shows the run's screen and needs to know
// which computer and thread it is on.
func (s *Service) Run(ctx context.Context, id string) (tunnel.RunInfo, error) {
	var info tunnel.RunInfo
	owner := s.Owner(ctx, "run", id)
	if owner == "" {
		if _, nobodys := s.Whose(ctx, "run", id); !nobodys && id != "" {
			return info, &wire.Error{Code: "unavailable", Message: "the project's computer is offline", Reason: "away"}
		}
		return info, wire.Errf("not_found", "no such run")
	}
	b, err := s.Ask(ctx, owner, &pb.HostFrame{Kind: tunnel.KindRunInfo, Body: []byte(id)})
	if err != nil {
		return info, err
	}
	err = json.Unmarshal(b, &info)
	return info, err
}

// Append has the computer that holds a stream append an event to it. False when the stream is the broker's own.
func (s *Service) Append(ctx context.Context, stream string, ev *pb.StreamEvent) bool {
	owner := s.StreamOwner(ctx, stream)
	if owner == "" {
		return false
	}
	s.mu.Lock()
	h := s.homes[owner]
	s.mu.Unlock()
	if body, err := proto.Marshal(ev); err == nil && h != nil && h.ready {
		_ = h.tun.Send(ctx, &pb.HostFrame{Kind: tunnel.KindAppend, Stream: stream, Body: body})
	}
	return true
}
