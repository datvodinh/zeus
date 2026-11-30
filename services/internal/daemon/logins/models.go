package logins

import (
	"context"
	"errors"
	"maps"
	"os"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/harness"
	"example.com/app/services/internal/harness/adapters/codex"
)

// onModelsProbe lists a harness's models with this machine's CLI, in the home and with the login a run would use,
// and reports the list (or why there is none) to the broker. One probe per harness runs at a time.
func (d *Service) OnModelsProbe(ctx context.Context, m *pb.ModelsProbe) {
	d.mu.Lock()
	if d.probing == nil {
		d.probing = map[string]bool{}
	}
	if d.probing[m.Harness] {
		d.mu.Unlock()
		return
	}
	d.probing[m.Harness] = true
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		delete(d.probing, m.Harness)
		d.mu.Unlock()
	}()
	out := &pb.Models{Harness: m.Harness, Login: m.Login, FetchedMs: time.Now().UnixMilli()}
	models, version, err := d.listModels(ctx, m)
	if err != nil {
		out.Error = err.Error()
		d.log.Warn("models probe", "harness", m.Harness, "err", err)
	}
	out.Models, out.CliVersion = models, version
	rctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if _, err := d.host.Call(rctx, &pb.Request{Params: &pb.Request_ModelsReport{ModelsReport: &pb.ModelsReport{Models: out}}}); err != nil {
		d.log.Warn("models report", "harness", m.Harness, "err", err)
	}
}

var (
	errNoList = errors.New("this CLI does not list its models")
	errNoCLI  = errors.New("the CLI is not installed on this computer")
)

func (d *Service) listModels(ctx context.Context, m *pb.ModelsProbe) ([]*pb.ModelInfo, string, error) {
	a, err := harness.Get(m.Harness)
	if err != nil {
		return nil, "", err
	}
	l, ok := a.(harness.Lister)
	if !ok {
		return nil, "", errNoList
	}
	bin := d.Bin(m.Harness)
	if bin == "" {
		return nil, "", errNoCLI
	}
	env := map[string]string{}
	maps.Copy(env, m.Env)
	if m.Harness == "claude-code" && m.Login == "subscription" {
		// The Claude token is kept here, not at the broker: the list is read signed in as runs are.
		if g, err := d.Grant(m.Harness); err == nil {
			maps.Copy(env, g.Env)
		}
	}
	s := harness.Spec{Binary: bin, Env: env}
	switch m.Harness {
	case "claude-code":
		if env["CLAUDE_CODE_OAUTH_TOKEN"] != "" {
			s.HomeDir = d.Home("claude-code")
		}
	case "codex":
		s.HomeDir = d.CodexHome()
		if env[codex.KeyEnv] != "" {
			s.HomeDir = d.Home("codex-key")
		}
	case "gemini-cli", "grok-build", "opencode":
		s.HomeDir = d.Home(m.Harness)
	}
	if s.HomeDir != "" {
		_ = os.MkdirAll(s.HomeDir, 0o700)
	}
	pctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	return l.Models(pctx, s)
}
