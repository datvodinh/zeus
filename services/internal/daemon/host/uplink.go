package host

import (
	"context"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/common/wire"
)

// Caller sends a request to the broker on the daemon's connection, waiting for one when the broker is away.
type Caller func(ctx context.Context, req *pb.Request) (*pb.Response, error)

// uplink makes this computer's end of the tunnel to the broker.
func (s *Service) uplink(call Caller) *tunnel.Tunnel {
	return tunnel.New(func(ctx context.Context, f *pb.HostFrame) error {
		_, err := call(ctx, &pb.Request{Params: &pb.Request_HostFrame{HostFrame: f}})
		return err
	}, s.serve, 0)
}

// Hello tells the broker this computer's project side runs, once it does: the broker answers with the mirror. The
// daemon calls it each time it connects, and Open when the project side starts.
func (s *Service) Hello(ctx context.Context) {
	s.mu.Lock()
	running, schema := s.side != nil, s.schema
	s.mu.Unlock()
	if !running {
		return
	}
	st, _ := structpb.NewStruct(map[string]any{"schema": float64(schema)})
	body, _ := proto.Marshal(st)
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if _, err := s.tun.Call(ctx, &pb.HostFrame{Kind: tunnel.KindHello, Body: body}); err != nil {
		s.log.Warn("hello to the broker", "err", err)
	}
}

// Got takes a frame the broker sent this computer.
func (s *Service) Got(ctx context.Context, f *pb.HostFrame) { s.tun.Got(ctx, f) }

func (s *Service) serve(ctx context.Context, f *pb.HostFrame) ([]byte, error) {
	switch f.Kind {
	case tunnel.KindMirror:
		return nil, s.mirror(ctx, f.Body)
	default:
		return nil, wire.Errf("bad_request", "this computer does not know %q", f.Kind)
	}
}
