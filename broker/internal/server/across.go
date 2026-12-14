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

// What the control side (sign-ins, secrets, your computers) reads and changes of a thread or a run: the computer
// that holds its project keeps its records, and is asked through the tunnel (tunnel.KindSideCall).

// runAnywhere reads a run.
func (s *Server) runAnywhere(ctx context.Context, id string) (store.Run, error) {
	if home := s.homes.Owner(ctx, "run", id); home != "" {
		info, err := s.homes.Run(ctx, id)
		return info.Run, err
	}
	return store.Run{}, wire.Errf("not_found", "no such run")
}

// ownRunAnywhere is a run, when it is on that computer.
func (s *Server) ownRunAnywhere(ctx context.Context, d *computers.Machine, id string) (store.Run, error) {
	r, err := s.runAnywhere(ctx, id)
	if err != nil {
		return r, err
	}
	if pgval.Text(r.MachineID) != d.ID {
		return r, wire.Errf("forbidden", "not your run")
	}
	return r, nil
}

// threadAnywhere reads a thread.
func (s *Server) threadAnywhere(ctx context.Context, id string) (store.Thread, error) {
	home := s.homes.Owner(ctx, "thread", id)
	if home == "" {
		return store.Thread{}, wire.Errf("not_found", "no such thread")
	}
	res, err := s.homes.Side(ctx, home, tunnel.SideCall{Op: tunnel.SideThread, Thread: id})
	if err != nil || res.Thread == nil {
		return store.Thread{}, wire.Errf("not_found", "no such thread")
	}
	return *res.Thread, nil
}

// setThreadState sets a thread's state and tells the apps.
func (s *Server) setThreadState(ctx context.Context, id, state, reason, fix string) store.Thread {
	home := s.homes.Owner(ctx, "thread", id)
	if home == "" {
		return store.Thread{ID: id}
	}
	res, err := s.homes.Side(ctx, home, tunnel.SideCall{Op: tunnel.SideThreadState, Thread: id, State: state, Reason: reason, Fix: fix})
	if err != nil || res.Thread == nil {
		return store.Thread{ID: id}
	}
	return *res.Thread
}

// setThreadSignIn writes down the sign-in a thread waits for and tells the apps.
func (s *Server) setThreadSignIn(ctx context.Context, id, signIn string) {
	if home := s.homes.Owner(ctx, "thread", id); home != "" {
		_, _ = s.homes.Side(ctx, home, tunnel.SideCall{Op: tunnel.SideThreadSignIn, Thread: id, SignIn: signIn})
	}
}

// replacePaused places paused threads again on every computer that holds projects.
func (s *Server) replacePaused(ctx context.Context) {
	// What changed (a computer's host scripts, a sign-in) reaches their mirror first, or they place as before.
	s.homes.Sync(ctx)
	for _, home := range s.homes.RunningHomes() {
		_, _ = s.homes.Side(ctx, home, tunnel.SideCall{Op: tunnel.SideReplacePaused})
	}
}

// machineRuns is how many runs are going on a computer and when it last ran one, across every computer that holds
// projects. A computer that is away adds nothing until it is back, so the last run is also kept here (machine_runs).
func (s *Server) machineRuns(ctx context.Context, machine string) (int, pgtype.Timestamptz) {
	var last pgtype.Timestamptz
	_ = s.pool.QueryRow(ctx, `SELECT last_run_at FROM machine_runs WHERE machine_id = $1`, machine).Scan(&last)
	kept := last
	n := 0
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
	if last.Valid && (!kept.Valid || last.Time.After(kept.Time)) {
		_, _ = s.pool.Exec(ctx, `INSERT INTO machine_runs (machine_id, last_run_at) VALUES ($1, $2)
			ON CONFLICT (machine_id) DO UPDATE SET last_run_at = GREATEST(machine_runs.last_run_at, EXCLUDED.last_run_at)`, machine, last)
	}
	return n, last
}
