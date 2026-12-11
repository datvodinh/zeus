package chat

import (
	"context"

	"example.com/app/project/threads"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// backOnPrimary: once the coordinator signed in for its first host, the projects in these records that passed over
// it go back to it. The records keep each project's host, so the side that holds them does it, wherever that is.
func (s *Coordinator) backOnPrimary(ctx context.Context) {
	hosts := s.host.Settings(ctx).CoordinatorHosts
	if len(hosts) == 0 || hosts[0].Harness != "opencode" || threads.ProviderOf(hosts[0].Harness, hosts[0].Model) != "openai" {
		return
	}
	prs, err := s.q.ListProjects(ctx)
	if err != nil {
		return
	}
	for _, p := range prs {
		cs, err := s.q.GetCoordinatorState(ctx, p.ID)
		if err != nil || cs.HostIndex == 0 {
			continue
		}
		if s.q.UpsertCoordinatorState(ctx, store.UpsertCoordinatorStateParams{ProjectID: p.ID}) != nil {
			continue
		}
		s.host.Emit(ctx, eventlog.ChatStream(p.ID), &pb.StreamEvent{Body: &pb.StreamEvent_HostChanged{HostChanged: &pb.HostChanged{
			Harness: hosts[0].Harness, Model: hosts[0].Model, Reason: "signed_in",
		}}})
	}
}
