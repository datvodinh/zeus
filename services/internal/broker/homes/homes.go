// Package homes is the broker's side of the computers that hold projects' records (ADR 0007). Such a computer runs
// the project side on its own database and says so; the broker keeps a tunnel to it and sends it what that project
// side reads from the control side: your computers, which of them are connected, and the workspace's settings.
package homes

import (
	"context"
	"log/slog"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/computers"
)

// Service keeps the tunnels.
type Service struct {
	pool   *pgxpool.Pool
	online *computers.Online
	logger *slog.Logger

	mu    sync.Mutex
	homes map[string]*home
	// syncing lets one mirror go out at a time, so a computer never takes an older one after a newer.
	syncing sync.Mutex
}

// home is one computer whose project side runs.
type home struct {
	// d is the daemon session the tunnel rides on; a new session gets a new tunnel.
	d      *computers.Machine
	tun    *tunnel.Tunnel
	schema int64
	// greeted is set once the computer said hello on this session; sent is the sum of the mirror it last took.
	greeted bool
	sent    [32]byte
}

func New(pool *pgxpool.Pool, online *computers.Online, logger *slog.Logger) *Service {
	return &Service{pool: pool, online: online, logger: logger, homes: map[string]*home{}}
}

// of is the home on this daemon session, made when the computer first speaks on it.
func (s *Service) of(d *computers.Machine) *home {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.homes[d.ID]
	if h != nil && h.d == d {
		return h
	}
	if h != nil {
		h.tun.Close()
	}
	h = &home{d: d}
	h.tun = tunnel.New(func(ctx context.Context, f *pb.HostFrame) error {
		return d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_HostFrame{HostFrame: f}})
	}, func(ctx context.Context, f *pb.HostFrame) ([]byte, error) { return s.serve(ctx, h, f) }, 0)
	s.homes[d.ID] = h
	return h
}

// FromHost takes a frame a computer sent on its daemon socket.
func (s *Service) FromHost(ctx context.Context, d *computers.Machine, f *pb.HostFrame) {
	s.of(d).tun.Got(context.WithoutCancel(ctx), f)
}

// MachineGone forgets the home on a session that ended.
func (s *Service) MachineGone(d *computers.Machine) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if h := s.homes[d.ID]; h != nil && h.d == d {
		h.tun.Close()
		delete(s.homes, d.ID)
	}
}

// Schemas is the records' schema version of each computer whose project side runs, by machine id.
func (s *Service) Schemas() map[string]int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]int64{}
	for id, h := range s.homes {
		if h.greeted {
			out[id] = h.schema
		}
	}
	return out
}

func (s *Service) serve(ctx context.Context, h *home, f *pb.HostFrame) ([]byte, error) {
	switch f.Kind {
	case tunnel.KindHello:
		var st structpb.Struct
		if err := proto.Unmarshal(f.Body, &st); err != nil {
			return nil, wire.Errf("bad_request", "hello does not parse")
		}
		s.mu.Lock()
		h.schema, h.greeted, h.sent = int64(st.Fields["schema"].GetNumberValue()), true, [32]byte{}
		s.mu.Unlock()
		s.logger.Info("project side running on a computer", "machine", h.d.ID, "schema", h.schema)
		go s.Sync(context.WithoutCancel(ctx))
		return nil, nil
	default:
		return nil, wire.Errf("bad_request", "the broker does not know %q", f.Kind)
	}
}
