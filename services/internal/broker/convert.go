package broker

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/computers"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/db/pgval"
	"example.com/app/services/internal/project/agents"
	"example.com/app/services/internal/project/threads"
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
