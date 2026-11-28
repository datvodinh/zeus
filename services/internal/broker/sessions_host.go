package broker

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/sessions"
)

// sessionsHost is what agent sessions need from the rest of the broker (it is the hub's host, less what it does not use).
type sessionsHost struct{ hubHost }

func envOf(t store.Thread) string { return sessions.EnvOf(t) }

func (s *Server) sessionTool(ctx context.Context, r store.Run, t store.Thread, tool string, args map[string]any) (string, error) {
	return s.sessions.Tool(ctx, r, t, tool, args)
}

func (s *Server) setThreadInbound(ctx context.Context, thread, inbound, by string) error {
	return s.sessions.SetInbound(ctx, thread, inbound, by)
}

// threadSpawn is New Thread: the new thread's detail.
func (s *Server) threadSpawn(ctx context.Context, who string, ts *pb.ThreadSpawn) (*pb.ThreadDetail, error) {
	id, err := s.sessions.Spawn(ctx, who, ts)
	if err != nil {
		return nil, err
	}
	return s.threadDetail(ctx, id)
}
