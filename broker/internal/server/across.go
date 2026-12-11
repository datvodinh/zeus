package server

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
)

// What the control side (sign-ins, secrets, your computers) reads and changes of a thread or a run, wherever its
// project's records are: in the broker's own, or on the computer that holds the project, which is asked
// through the tunnel (tunnel.KindSideCall).

// runAnywhere reads a run.
func (s *Server) runAnywhere(ctx context.Context, id string) (store.Run, error) {
	if home := s.homes.Owner(ctx, "run", id); home != "" {
		info, err := s.homes.Run(ctx, id)
		return info.Run, err
	}
	return s.q.GetRun(ctx, id)
}

// ownRunAnywhere is a run, when it is on that computer.
func (s *Server) ownRunAnywhere(ctx context.Context, d *computers.Machine, id string) (store.Run, error) {
	if home := s.homes.Owner(ctx, "run", id); home != "" {
		info, err := s.homes.Run(ctx, id)
		if err != nil {
			return info.Run, err
		}
		if pgval.Text(info.Run.MachineID) != d.ID {
			return info.Run, wire.Errf("forbidden", "not your run")
		}
		return info.Run, nil
	}
	return s.ownRun(ctx, d, id)
}

// threadAnywhere reads a thread.
func (s *Server) threadAnywhere(ctx context.Context, id string) (store.Thread, error) {
	if home := s.homes.Owner(ctx, "thread", id); home != "" {
		res, err := s.homes.Side(ctx, home, tunnel.SideCall{Op: tunnel.SideThread, Thread: id})
		if err != nil || res.Thread == nil {
			return store.Thread{}, wire.Errf("not_found", "no such thread")
		}
		return *res.Thread, nil
	}
	return s.q.GetThread(ctx, id)
}

// setThreadState sets a thread's state and tells the apps.
func (s *Server) setThreadState(ctx context.Context, id, state, reason, fix string) store.Thread {
	if home := s.homes.Owner(ctx, "thread", id); home != "" {
		res, err := s.homes.Side(ctx, home, tunnel.SideCall{Op: tunnel.SideThreadState, Thread: id, State: state, Reason: reason, Fix: fix})
		if err != nil || res.Thread == nil {
			return store.Thread{ID: id}
		}
		return *res.Thread
	}
	return s.Hub.SetState(ctx, id, state, reason, fix)
}

// setThreadSignIn writes down the sign-in a thread waits for and tells the apps.
func (s *Server) setThreadSignIn(ctx context.Context, id, signIn string) {
	if home := s.homes.Owner(ctx, "thread", id); home != "" {
		_, _ = s.homes.Side(ctx, home, tunnel.SideCall{Op: tunnel.SideThreadSignIn, Thread: id, SignIn: signIn})
		return
	}
	if t, err := s.q.SetThreadSignIn(ctx, store.SetThreadSignInParams{ID: id, SignIn: signIn}); err == nil {
		s.Hub.EmitState(ctx, t)
	}
}

// replacePaused places paused threads again, here and on every computer that holds projects.
func (s *Server) replacePaused(ctx context.Context) {
	// What changed (a computer's host scripts, a sign-in) reaches their mirror first, or they place as before.
	s.homes.Sync(ctx)
	for _, home := range s.homes.RunningHomes() {
		_, _ = s.homes.Side(ctx, home, tunnel.SideCall{Op: tunnel.SideReplacePaused})
	}
	done := s.homes.Own()
	defer done()
	s.Hub.ReplacePaused(ctx)
}

// machineRuns is how many runs are going on a computer and when it last ran one, across every place that holds
// projects. A computer that is away adds nothing until it is back.
func (s *Server) machineRuns(ctx context.Context, machine string) (int, pgtype.Timestamptz) {
	runs, _ := s.q.ActiveRunsOnMachine(ctx, pgval.PText(machine))
	last, _ := s.q.LastRunAtOnMachine(ctx, pgval.PText(machine))
	n := len(runs)
	for _, home := range s.homes.RunningHomes() {
		res, err := s.homes.Side(ctx, home, tunnel.SideCall{Op: tunnel.SideMachineRuns, Machine: machine})
		if err != nil {
			continue
		}
		n += res.Runs
		if at := time.UnixMilli(res.LastMs); res.LastMs > 0 && (!last.Valid || at.After(last.Time)) {
			last = pgtype.Timestamptz{Time: at, Valid: true}
		}
	}
	return n, last
}
