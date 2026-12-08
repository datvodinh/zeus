package server

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/project/agents"
	"example.com/app/project/threads"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

func text(t pgtype.Text) string { return pgval.Text(t) }

// The thread and machine converters live with their packages; these keep the short names the broker uses.
type machineFacts = computers.Facts

func factsOf(m store.Machine) machineFacts    { return computers.FactsOf(m) }
func providerOf(harness, model string) string { return threads.ProviderOf(harness, model) }
func usableHarnesses(m store.Machine, has []string, as []*pb.Agent) []string {
	return agents.Usable(m, has, as)
}

// daemonSess is one connected, approved machine.
type daemonSess = computers.Machine

// ownRun checks a run belongs to this machine.
func (s *Server) ownRun(ctx context.Context, d *daemonSess, runID string) (store.Run, error) {
	return s.OwnRun(ctx, d, runID)
}

func (s *Server) daemonFor(machine string) *daemonSess {
	return s.online.Get(machine)
}
