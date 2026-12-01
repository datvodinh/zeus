package broker

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/github"
	"example.com/app/services/internal/common/who"
	"example.com/app/services/internal/db/gen/store"
	"example.com/app/services/internal/seam"
)

// forgeGitHub is the forge's way to GitHub: the GitHub App when one is set up, and the API pull requests open on.
type forgeGitHub struct {
	// app is the broker's App as this workspace may use it.
	app *github.Gate
	api string
}

func (g forgeGitHub) App() (web, host string, ok bool) {
	app := g.app.App()
	if app == nil {
		return "", "", false
	}
	return app.Web, app.Host(), true
}

func (g forgeGitHub) AppToken(ctx context.Context, repos []string) (string, time.Time, error) {
	t, err := g.app.TokenFor(ctx, repos)
	return t.Value, t.Expires, err
}

func (g forgeGitHub) ChecksToken(ctx context.Context, repos []string) (string, error) {
	t, err := g.app.ChecksTokenFor(ctx, repos)
	return t.Value, err
}

func (g forgeGitHub) On(repo, token string) seam.Repo { return github.On(g.api, repo, token) }

// controlHost is what the project side asks of the control side beyond the seam's services (side.Control).
type controlHost struct{ s *Server }

func (h controlHost) CertMachine(r *http.Request) (string, int, string) {
	m, _, code, why := h.s.pairing.CertMachine(r)
	return m.ID, code, why
}

func (h controlHost) MachineView(ctx context.Context, m store.Machine) *pb.Machine {
	return h.s.machines.View(ctx, m)
}

func (h controlHost) Machines(ctx context.Context) ([]*pb.Machine, error) {
	return h.s.machines.List(ctx)
}

func (h controlHost) DecideMachine(ctx context.Context, who who.Identity, id, decision string) error {
	return h.s.machines.Decide(ctx, who.UserID, id, decision)
}

func (h controlHost) MachinesChanged(ctx context.Context, machines ...string) {
	for _, m := range machines {
		if m != "" {
			h.s.machines.Changed(ctx, m)
		}
	}
}

// SaveRule adds the rule to the saved ones, and sends it on to the computers that hold projects.
func (h controlHost) SaveRule(ctx context.Context, rule []byte) error {
	var saved []json.RawMessage
	if b, err := h.s.q.GetSetting(ctx, "policy.saved"); err == nil {
		_ = json.Unmarshal(b, &saved)
	}
	b, err := json.Marshal(append(saved, rule))
	if err != nil {
		return err
	}
	if err := h.s.q.PutSetting(ctx, store.PutSettingParams{Key: "policy.saved", Value: b}); err != nil {
		return err
	}
	h.s.homes.Sync(ctx)
	return nil
}

func (h controlHost) PushApproval(ap *pb.Approval) { h.s.pushApproval(ap) }

func (h controlHost) PushQuestion(q *pb.Question) { h.s.pushQuestion(q) }

// daemonsHost is what the daemon socket needs from the rest of the broker.
type daemonsHost struct{ s *Server }

func (h daemonsHost) Emit(ctx context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	return h.s.emit(ctx, stream, ev)
}

func (h daemonsHost) MachineView(ctx context.Context, m store.Machine) *pb.Machine {
	return h.s.machines.View(ctx, m)
}
