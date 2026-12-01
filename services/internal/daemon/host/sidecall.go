package host

import (
	"context"
	"encoding/json"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/tunnel"
	"example.com/app/services/internal/common/wire"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/db/pgval"
	"example.com/app/services/internal/seam"
)

// sideCall answers what the control side asks about the projects whose records are here (tunnel.KindSideCall).
func (s *Service) sideCall(ctx context.Context, body []byte) ([]byte, error) {
	sd, err := s.running()
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	pool := s.pool
	s.mu.Unlock()
	if pool == nil {
		return nil, errNotRunning
	}
	var c tunnel.SideCall
	if json.Unmarshal(body, &c) != nil {
		return nil, wire.Errf("bad_request", "the call does not parse")
	}
	q := store.New(pool)
	var out tunnel.SideReply
	switch c.Op {
	case tunnel.SideThread:
		t, err := q.GetThread(ctx, c.Thread)
		if err != nil {
			return nil, wire.Errf("not_found", "no such thread")
		}
		out.Thread = &t
	case tunnel.SideThreadState:
		t := sd.Hub.SetState(ctx, c.Thread, c.State, c.Reason, c.Fix)
		out.Thread = &t
	case tunnel.SideThreadSignIn:
		t, err := q.SetThreadSignIn(ctx, store.SetThreadSignInParams{ID: c.Thread, SignIn: c.SignIn})
		if err != nil {
			return nil, wire.Errf("not_found", "no such thread")
		}
		sd.Hub.EmitState(ctx, t)
		out.Thread = &t
	case tunnel.SideCancelRevoked:
		r, err := q.GetRun(ctx, c.Run)
		if err != nil {
			return nil, wire.Errf("not_found", "no such run")
		}
		if d := s.online.Get(pgval.Text(r.MachineID)); d != nil {
			sd.Hub.ReleaseWhenStopped(r.ID)
			_ = d.Conn.Push(ctx, &pb.Event{Kind: &pb.Event_RunCancel{RunCancel: &pb.RunCancel{Run: r.ID, Reason: "credential revoked"}}})
		}
	case tunnel.SideReplacePaused:
		go sd.Hub.ReplacePaused(context.WithoutCancel(ctx))
	case tunnel.SideMachineRuns:
		runs, _ := q.ActiveRunsOnMachine(ctx, pgval.PText(c.Machine))
		out.Runs = len(runs)
		if last, err := q.LastRunAtOnMachine(ctx, pgval.PText(c.Machine)); err == nil && last.Valid {
			out.LastMs = last.Time.UnixMilli()
		}
	case tunnel.SideProjectMessage:
		if err := sd.Coordinator.FromProject(ctx, seam.ProjectMessage{From: c.From, FromName: c.FromName, To: c.Project, Text: c.Text}); err != nil {
			return nil, err
		}
	default:
		return nil, wire.Errf("bad_request", "this computer does not know %q", c.Op)
	}
	return json.Marshal(out)
}
