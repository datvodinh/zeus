package homes

import (
	"context"
	"encoding/json"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/common/wire"
)

// Side asks the project side on a computer to read or change something of a project it holds.
func (s *Service) Side(ctx context.Context, machine string, c tunnel.SideCall) (tunnel.SideReply, error) {
	var out tunnel.SideReply
	body, err := json.Marshal(c)
	if err != nil {
		return out, err
	}
	res, err := s.Ask(ctx, machine, &pb.HostFrame{Kind: tunnel.KindSideCall, Body: body})
	if err != nil {
		return out, err
	}
	if json.Unmarshal(res, &out) != nil {
		return out, wire.Errf("internal", "the project's computer sent an answer that does not parse")
	}
	return out, nil
}
