package workplace

import (
	"context"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/coordinator"
	"example.com/app/worker/daemon/doors"
)

// NoLoginError is why there is nothing on this computer that a coordinator's program could run on. Nobody is waited for:
// another host takes over.
type NoLoginError struct{ error }

// coordinates says that the agent is a project's coordinator. It has an empty folder, a sign-in of this computer and its
// own tools, which the project's side carries out: no shell, no files, no desktop, and nothing of the connections.
func (p *Place) coordinates() bool { return p.a.GetAgent().GetWake() != "" }

func (p *Place) asCoordinator(ctx context.Context, model string) (Program, error) {
	h := p.a.Run.Harness
	prog := Program{Binary: p.d.cfg.HarnessBins[h], Brief: coordinator.Brief, Env: map[string]string{}, Allowed: coordinator.Allowed()}
	var err error
	switch h {
	case "gemini-cli", "opencode":
		p.on("subscription")
		if prog.Env, prog.Home, err = p.d.cfg.Coordinator.Login(p.a.Agent.Wake, &pb.CoordinatorHost{Harness: h, Model: model}); err != nil {
			err = NoLoginError{err}
		} else if len(prog.Env) > 0 {
			p.on("api_key") // a sign-in would be in its home
		}
	default:
		// What the threads here run on.
		prog.Home, err = p.signIn(ctx, prog.Env, model, "")
	}
	return prog, err
}

func (p *Place) itsTools(id string) doors.Config {
	return doors.Config{
		ID: id, Harness: p.a.Run.Harness, Cwd: p.cwd, Self: p.d.cfg.Self, Behind: p,
		Only: &doors.Server{Name: "coordinator", Tools: coordinator.Tools(), Helper: "coordinator-mcp"},
	}
}
