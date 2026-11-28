package broker

import (
	"context"
	"errors"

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

// The thread and machine converters live with their packages; these keep the short names the broker uses.
type machineFacts = fleet.Facts

type startThreadArgs = threads.StartArgs

func factsOf(m store.Machine) machineFacts    { return fleet.FactsOf(m) }
func needsFromJSON(b []byte) *pb.Needs        { return threads.NeedsFromJSON(b) }
func providerOf(harness, model string) string { return threads.ProviderOf(harness, model) }
func usableHarnesses(m store.Machine, has []string, as []*pb.Agent) []string {
	return agents.Usable(m, has, as)
}

// daemonSess is one connected, approved machine.
type daemonSess = fleet.Machine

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
