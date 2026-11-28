package broker

import (
	"context"
	"slices"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/auth"
	"example.com/app/services/internal/broker/db/gen/store"
	"example.com/app/services/internal/broker/eventlog"
	"example.com/app/services/internal/broker/fleet"
	"example.com/app/services/internal/broker/logins"
	"example.com/app/services/internal/broker/models"
)

// loginsHost is what the logins package may use from the rest of the broker.
type loginsHost struct{ s *Server }

func (h loginsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h loginsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}

func (h loginsHost) MachineName(ctx context.Context, id string) string {
	return h.s.hub.MachineName(ctx, id)
}

func (h loginsHost) OwnRun(ctx context.Context, d *fleet.Machine, run string) (store.Run, error) {
	return h.s.ownRun(ctx, d, run)
}

func (h loginsHost) SetThreadState(ctx context.Context, id, state, reason, fix string) store.Thread {
	return h.s.hub.SetState(ctx, id, state, reason, fix)
}

func (h loginsHost) EmitThreadState(ctx context.Context, t store.Thread) { h.s.hub.EmitState(ctx, t) }

func (h loginsHost) ReplacePaused(ctx context.Context) { h.s.hub.ReplacePaused(ctx) }

func (h loginsHost) SetCredential(ctx context.Context, who auth.Identity, c *pb.CredentialSet) error {
	return h.s.credentials.Set(ctx, who, c)
}

func (h loginsHost) RevokeCredential(ctx context.Context, who auth.Identity, c *pb.CredentialRevoke) error {
	return h.s.credentials.Revoke(ctx, who, c)
}

func (h loginsHost) ModelsChanged(ctx context.Context, harness string) {
	if slices.Contains(models.Harnesses, harness) {
		h.s.models.Probe(ctx, harness, "")
	}
}

func (h loginsHost) HasHarness(m store.Machine, harness string) bool {
	return slices.Contains(factsOf(m).Harnesses, harness)
}

func (h loginsHost) Provider(harness, model string) string { return providerOf(harness, model) }

// backOnPrimary: once the coordinator signed in for the first host, projects that passed over it go back to it.
func (h loginsHost) BackOnPrimary(ctx context.Context) {
	s := h.s
	hosts := s.settings(ctx).CoordinatorHosts
	if len(hosts) == 0 || hosts[0].Harness != "opencode" || providerOf(hosts[0].Harness, hosts[0].Model) != "openai" || hosts[0].Login == "api_key" {
		return
	}
	rows, err := s.pool.Query(ctx, `UPDATE coordinator_state SET host_index = 0, host_session = '', switched_until = NULL WHERE host_index > 0 RETURNING project_id`)
	if err != nil {
		return
	}
	var projects []string
	for rows.Next() {
		var p string
		if rows.Scan(&p) == nil {
			projects = append(projects, p)
		}
	}
	rows.Close()
	for _, p := range projects {
		s.emit(ctx, eventlog.ChatStream(p), &pb.StreamEvent{Body: &pb.StreamEvent_HostChanged{HostChanged: &pb.HostChanged{Harness: hosts[0].Harness, Model: hosts[0].Model, Reason: "signed_in"}}})
	}
}

const (
	pausedSignedOut = logins.PausedSignedOut
	loginKind       = logins.Kind
)
