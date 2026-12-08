package logins

import (
	"context"
	"errors"
	"maps"
	"os"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/internal/harness"
	"example.com/app/worker/daemon/internal/harness/adapters"
	"example.com/app/worker/daemon/internal/harness/adapters/codex"
)

// OnModelsProbe lists a harness's models with this machine's CLI, in the home and with the sign-in or key a run
// here would use, and reports the list (or why there is none) to the broker. One probe per harness runs at a time.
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
	out := &pb.Models{Harness: m.Harness, FetchedMs: time.Now().UnixMilli()}
	models, version, login, err := d.listModels(ctx, m.Harness)
	if err != nil {
		out.Error = err.Error()
		d.log.Warn("models probe", "harness", m.Harness, "err", err)
	}
	out.Models, out.CliVersion, out.Login = models, version, login
	rctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if _, err := d.link.Call(rctx, &pb.Request{Params: &pb.Request_ModelsReport{ModelsReport: &pb.ModelsReport{Models: out}}}); err != nil {
		d.log.Warn("models report", "harness", m.Harness, "err", err)
	}
}

var (
	errNoList = errors.New("this CLI does not list its models")
	errNoCLI  = errors.New("the CLI is not installed on this computer")
)

// listModels asks the CLI. login is what the list was read with: this computer's own sign-in (subscription), or a
// key from the daemon's environment (api_key).
func (d *Service) listModels(ctx context.Context, h string) (models []*pb.ModelInfo, version, login string, err error) {
	login = "subscription"
	a, err := adapters.Get(h)
	if err != nil {
		return nil, "", login, err
	}
	l, ok := a.(harness.Lister)
	if !ok {
		return nil, "", login, errNoList
	}
	bin := d.Bin(h)
	if bin == "" {
		return nil, "", login, errNoCLI
	}
	s := harness.Spec{Binary: bin, Env: map[string]string{}}
	keys := KeyEnv(h)
	switch h {
	case "claude-code":
		// The machine's own config folder; the CLI reads a key or a token from the daemon's environment itself.
		if _, kind := ClaudeOn(); kind == "api_key" {
			login = "api_key"
		}
	case "codex":
		s.HomeDir = d.CodexHome()
		if !signedInHome(s.HomeDir) && keys[codex.KeyEnv] != "" {
			s.HomeDir, login = d.Home("codex-key"), "api_key"
			s.Env[codex.KeyEnv] = keys[codex.KeyEnv]
		}
	case "grok-build":
		s.HomeDir = d.Home(h)
		if ok, _ := d.GrokSigner().SignedIn(ctx); !ok && len(keys) > 0 {
			login = "api_key"
			maps.Copy(s.Env, keys)
		}
	case "gemini-cli":
		s.HomeDir = d.Home(h)
		if len(keys) > 0 {
			login = "api_key"
			maps.Copy(s.Env, keys)
		}
	case "opencode":
		// Every provider this computer has a key for shows in the list, beside the ChatGPT sign-in OpenCode keeps.
		s.HomeDir = d.Home(h)
		maps.Copy(s.Env, keys)
		if ok, _ := d.OpenCodeSigner().SignedIn(ctx); !ok && len(keys) > 0 {
			login = "api_key"
		}
	}
	if s.HomeDir != "" {
		_ = os.MkdirAll(s.HomeDir, 0o700)
	}
	pctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	models, version, err = l.Models(pctx, s)
	return models, version, login, err
}
