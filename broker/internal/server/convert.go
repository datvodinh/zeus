package server

import (
	"example.com/app/project/agents"
	"example.com/app/project/threads"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

// The thread and machine converters live with their packages; these keep the short names the broker uses.
type machineFacts = computers.Facts

func factsOf(m store.Machine) machineFacts    { return computers.FactsOf(m) }
func providerOf(harness, model string) string { return threads.ProviderOf(harness, model) }
func usableHarnesses(m store.Machine, has []string, as []*pb.Agent) []string {
	return agents.Usable(m, has, as)
}
