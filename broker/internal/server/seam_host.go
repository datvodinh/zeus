package server

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"example.com/app/broker/pkg/github"
	"example.com/app/broker/pkg/pushgate"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/common/who"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/seam"
	"example.com/app/shared/seam/remote"
)

// forgeGitHub is the forge's way to GitHub: the GitHub App when one is set up, and the API pull requests open on.
type forgeGitHub struct {
	// app is the broker's App as this workspace may use it.
	app *github.Gate
	api string
	// permits is the broker's gate for pushes, and writes refuses a repository another computer's project has.
	permits *pushgate.Service
	writes  func(ctx context.Context, host, repo string) error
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

// ReadToken is what a GitHub token leaves the broker as: one that only reads.
func (g forgeGitHub) ReadToken(ctx context.Context, repos []string) (string, time.Time, error) {
	t, err := g.app.ReadTokenFor(ctx, repos)
	return t.Value, t.Expires, err
}

// PushPermit lets machine push refs of repo through the broker's gate, for a project the broker holds itself; a
// project's computer asks through the seam instead (remote.Server).
func (g forgeGitHub) PushPermit(ctx context.Context, machine, repo string, refs []string) (string, error) {
	if g.permits == nil || machine == "" {
		return "", errors.New("a permit to push is given only to a computer")
	}
	repo = strings.ToLower(repo)
	if err := g.writes(ctx, "", repo); err != nil {
		return "", err
	}
	return g.permits.Issue(machine, repo, refs), nil
}

func (g forgeGitHub) ChecksToken(ctx context.Context, repos []string) (string, error) {
	t, err := g.app.ChecksTokenFor(ctx, repos)
	return t.Value, err
}

func (g forgeGitHub) On(repo, token string) seam.Repo { return github.On(g.api, repo, token) }

func (g forgeGitHub) Repositories(ctx context.Context) ([]seam.RepoInfo, []string, error) {
	return g.app.Repositories(ctx)
}

func (g forgeGitHub) MakeRepository(ctx context.Context, owner, name string) error {
	return g.app.MakeRepository(ctx, owner, name)
}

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

// DecideMachine is how a pair card decides its computer: the project side checks the step-up before it decides the
// card, and this checks again, since a computer that holds projects reaches this too.
func (h controlHost) DecideMachine(ctx context.Context, who who.Identity, id, decision string) error {
	if decision == "approve" && !h.s.auth.SteppedUp(ctx, who) {
		return &wire.Error{Code: "forbidden", Message: "Confirm with your passkey to approve a new computer", Reason: "passkey"}
	}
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

// Projects are all your projects, on your computers.
func (h controlHost) Projects(ctx context.Context) ([]seam.ProjectName, error) {
	var out []seam.ProjectName
	for id, name := range h.s.homes.Names(ctx) {
		out = append(out, seam.ProjectName{ID: id, Name: name})
	}
	slices.SortFunc(out, func(a, b seam.ProjectName) int { return cmp.Compare(a.Name+a.ID, b.Name+b.ID) })
	return out, nil
}

// MessageProject hands the coordinator of one of your projects a message from the coordinator of another, wherever
// each is. A computer speaks only for a project it holds, and the name shown is the one the broker knows.
func (h controlHost) MessageProject(ctx context.Context, m seam.ProjectMessage) error {
	if h.s.homes.Owner(ctx, "project", m.From) != remote.Host(ctx) {
		return wire.Errf("forbidden", "that project is not on the computer that asks")
	}
	m.FromName = ""
	all, err := h.Projects(ctx)
	if err != nil {
		return err
	}
	known := false
	for _, p := range all {
		if p.ID == m.From {
			m.FromName = p.Name
		}
		known = known || p.ID == m.To
	}
	if !known || m.FromName == "" {
		return wire.Errf("not_found", "no such project")
	}
	home := h.s.homes.Owner(ctx, "project", m.To)
	if home == "" {
		return wire.Errf("not_found", "no such project")
	}
	_, err = h.s.homes.Side(ctx, home, tunnel.SideCall{Op: tunnel.SideProjectMessage, Project: m.To, From: m.From, FromName: m.FromName, Text: m.Text})
	// Away is the one refusal that says the message did not reach that computer: the sender keeps it for later.
	if we, ok := errors.AsType[*wire.Error](err); ok && we.Code == "unavailable" && we.Reason == "away" {
		return seam.ErrAway
	}
	return err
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

func (h daemonsHost) ReplacePaused(ctx context.Context) { h.s.replacePaused(ctx) }

func (h daemonsHost) Audit(ctx context.Context, actor, action string, detail any) {
	h.s.audit(ctx, actor, action, detail)
}
