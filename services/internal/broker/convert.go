package broker

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/agents"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/db/pgval"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/threads"
	"example.com/app/services/internal/common/wire"
)

func ms(t pgtype.Timestamptz) int64 { return pgval.Ms(t) }

func text(t pgtype.Text) string { return pgval.Text(t) }

func ptext(s string) pgtype.Text { return pgval.PText(s) }

func machinePB(m store.Machine, online bool, running int, lastRun pgtype.Timestamptz) *pb.Machine {
	f := factsOf(m)
	activity := "off"
	if online {
		activity = "idle"
		if running > 0 {
			activity = "work"
		}
	}
	return &pb.Machine{
		Id: m.ID, Name: m.Name, Role: m.Role, Env: m.Env, Os: m.Os, Arch: m.Arch, Apps: f.Apps, Harnesses: usableHarnesses(m, f.Harnesses, nil),
		Repos: f.Repos, Status: m.Status, Online: online, Activity: activity, LastSeenMs: ms(m.LastSeen), Version: m.Version,
		Sandbox: f.Sandbox, HostScripts: f.HostScripts, Commands: f.Commands, LastActiveMs: ms(lastRun),
		Screen: &pb.MachineScreen{Sandbox: f.Desktops, Host: f.HostScreen, HostOn: f.HostShown(), AgentsOnHost: f.AgentsOnScreen()},
	}
}

// The thread and machine converters live with their packages; these keep the short names the broker uses.
type machineFacts = fleet.Facts

type startThreadArgs = threads.StartArgs

func factsOf(m store.Machine) machineFacts      { return fleet.FactsOf(m) }
func needsFromJSON(b []byte) *pb.Needs          { return threads.NeedsFromJSON(b) }
func threadPB(t store.Thread) *pb.Thread        { return threads.PB(t) }
func runPB(r store.Run, machine string) *pb.Run { return threads.RunPB(r, machine) }
func providerOf(harness, model string) string   { return threads.ProviderOf(harness, model) }
func usableHarnesses(m store.Machine, has []string, as []*pb.Agent) []string {
	return agents.Usable(m, has, as)
}

func usagePB(u store.UsageMeter, running, maxParallel int32, capUSD float64) *pb.Usage {
	return threads.UsagePB(u, running, maxParallel, capUSD)
}

// daemonSess is one connected, approved machine.
type daemonSess = fleet.Machine

func tsz(t time.Time) pgtype.Timestamptz { return pgval.Tsz(t) }

// ownRun checks a run belongs to this machine.
func (s *Server) ownRun(ctx context.Context, d *daemonSess, runID string) (store.Run, error) {
	r, err := s.q.GetRun(ctx, runID)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, wire.Errf("not_found", "no such run")
	} else if err != nil {
		return r, err
	}
	if text(r.MachineID) != d.ID {
		return r, wire.Errf("forbidden", "not your run")
	}
	return r, nil
}

func (s *Server) daemonFor(machine string) *daemonSess {
	return s.online.Get(machine)
}
