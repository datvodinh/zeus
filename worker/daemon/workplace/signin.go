package workplace

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"example.com/app/shared/common/modelkeys"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/adapters/codex"
	"example.com/app/worker/daemon/logins"
)

// ensureLogin waits until the harness is signed in on this machine by its own device sign-in; the code waits in the
// Inbox and what the CLI writes stays here. Only the end of ctx gives up; ErrNoDevice says the harness cannot sign in
// here at all. A coordinator waits for nobody (NoLoginError).
func (p *Place) ensureLogin(ctx context.Context, s logins.Signer) error {
	if s.Bin == "" {
		return errors.New(s.Harness + " is not installed on this machine")
	}
	for {
		ok, err := s.SignedIn(ctx)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if p.coordinates() {
			return NoLoginError{fmt.Errorf("%s is not signed in on %s", s.Harness, p.machineName())}
		}
		if err := p.waitSignIn(ctx, s.Harness, p.d.logins.For(s)); err != nil {
			return err
		}
	}
}

func (p *Place) waitSignIn(ctx context.Context, name string, f *logins.SignIn) error {
	f.Wait(1)
	defer f.Wait(-1)
	select {
	case <-f.Ready():
	case <-ctx.Done():
		return errors.New("stopped")
	}
	if dv := f.Code(); dv.Code != "" {
		p.d.logins.Report(ctx, &pb.LoginReport{Harness: name, Run: p.id, Code: dv.Code, Url: dv.URL, ExpiresMs: dv.Expires.UnixMilli()})
	}
	select {
	case <-f.Done():
	case <-ctx.Done():
		return errors.New("stopped")
	}
	if errors.Is(f.Err(), harness.ErrNoDevice) {
		return f.Err()
	}
	if f.Err() != nil {
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
			return errors.New("stopped")
		}
	}
	return nil
}

// machineName is this computer as the person named it.
func (p *Place) machineName() string {
	if n := p.a.Run.GetMachineName(); n != "" {
		return n
	}
	return "this machine"
}

// noKey is why an agent that needs a provider's key cannot start here, with what to do about it.
func (p *Place) noKey(provider, variable string) error {
	return fmt.Errorf("No %s key on %s: set %s in the daemon's environment", provider, p.machineName(), variable) //nolint:staticcheck // ST1005: shown to the person as it is, a sentence of its own
}

// useKey gives the harness a provider key from the daemon's own environment, and notes that the agent is on a key.
func (p *Place) useKey(env map[string]string, variable string) bool {
	k := os.Getenv(variable)
	if k == "" {
		return false
	}
	env[variable] = k
	p.knows(k)
	p.on("api_key")
	return true
}

func (p *Place) on(login string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.login = login
}

// signIn settles what the agent runs on, which is always this computer's own: the CLI's sign-in here, a provider key
// from the daemon's environment, or the CLI's device sign-in raised in the Inbox and kept here. The broker sends none
// of them. It gives the harness's home. session is the one it goes on with.
func (p *Place) signIn(ctx context.Context, env map[string]string, model, session string) (home string, err error) {
	p.on("subscription")
	h := p.a.Run.Harness
	switch h {
	case "claude-code":
		// The machine's own config folder and sign-in. The CLI inherits the daemon's environment, so a key or a token
		// set there (ANTHROPIC_API_KEY, CLAUDE_CODE_OAUTH_TOKEN) reaches it without the daemon touching it.
		if _, kind := logins.ClaudeOn(); kind == "api_key" {
			p.on(kind)
		}
		if session != "" {
			carryClaudeSession(machineClaudeDir(), []string{p.d.logins.Home(h)}, p.cwd, session)
		}
		// One memory for the project, in the broker: Claude Code's own per-machine memory stays off.
		env["CLAUDE_CODE_DISABLE_AUTO_MEMORY"] = "1"
	case "computer-use":
		if !p.useKey(env, "ANTHROPIC_API_KEY") {
			return "", p.noKey("Anthropic", "ANTHROPIC_API_KEY")
		}
	case "codex":
		s := p.d.logins.CodexSigner()
		if in, _ := signedIn(ctx, s); in {
			return s.Home, nil
		}
		if p.useKey(env, codex.KeyEnv) {
			return p.d.logins.Home("codex-key"), nil
		}
		return s.Home, p.ensureLogin(ctx, s)
	case "gemini-cli":
		if !p.useKey(env, "GEMINI_API_KEY") {
			return "", p.noKey("Gemini", "GEMINI_API_KEY")
		}
		return p.d.logins.Home(h), nil
	case "grok-build":
		s := p.d.logins.GrokSigner()
		if in, _ := signedIn(ctx, s); in || p.useKey(env, "XAI_API_KEY") {
			return s.Home, nil
		}
		return s.Home, p.ensureLogin(ctx, s)
	case "opencode":
		return p.d.logins.Home(h), p.openCodeSignIn(ctx, env, model)
	}
	return "", nil
}

func signedIn(ctx context.Context, s logins.Signer) (bool, error) {
	if s.Bin == "" {
		return false, nil
	}
	return s.SignedIn(ctx)
}

// openCodeSignIn: OpenCode takes any provider, named by the model ("openrouter/…"). An OpenAI model runs on the ChatGPT
// sign-in OpenCode keeps here, or on OPENAI_API_KEY where that cannot work. Any other runs on its provider's key from
// the daemon's environment, which the adapter writes to a file only the agent reads.
func (p *Place) openCodeSignIn(ctx context.Context, env map[string]string, model string) error {
	provider, _, _ := strings.Cut(model, "/")
	if model == "" {
		// The CLI's own default model: every key this computer has, and the CLI picks.
		for v := range logins.KeyEnv("opencode") {
			p.useKey(env, v)
		}
		return nil
	}
	variable := modelkeys.ByProvider[provider]
	switch {
	case provider == "opencode" || variable == "":
		// A free model, or a provider this daemon knows no key variable for: the CLI says what it lacks.
		return nil
	case provider != "openai":
		if !p.useKey(env, variable) {
			return p.noKey(provider, variable)
		}
		return nil
	}
	s := p.d.logins.OpenCodeSigner()
	if in, _ := signedIn(ctx, s); in {
		return nil
	}
	unavailable := p.d.logins.ChatGPTUnavailable()
	if _, err := os.Stat(unavailable); err != nil {
		err := p.ensureLogin(ctx, s)
		if err == nil || !errors.Is(err, harness.ErrNoDevice) {
			return err
		}
		// The ChatGPT sign-in cannot work here (this OpenCode has no device flow): remembered, so nobody is asked
		// again, and the agent takes the key this computer has.
		p.d.log.Warn("opencode chatgpt sign-in unavailable", "err", err)
		_ = os.MkdirAll(s.Home, 0o700)
		_ = os.WriteFile(unavailable, []byte(err.Error()), 0o600)
	}
	if p.useKey(env, variable) {
		return nil
	}
	return p.noKey(provider, variable)
}
