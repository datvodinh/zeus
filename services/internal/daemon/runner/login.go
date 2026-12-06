package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common/modelkeys"
	"example.com/app/services/internal/daemon/logins"
	"example.com/app/services/internal/harness"
	"example.com/app/services/internal/harness/adapters/codex"
)

// The run's side of signing in: where each harness's home is, and holding a run until its sign-in is there.

func (d *Runner) home(name string) string       { return d.logins.Home(name) }
func (d *Runner) codexSigner() logins.Signer    { return d.logins.CodexSigner() }
func (d *Runner) grokSigner() logins.Signer     { return d.logins.GrokSigner() }
func (d *Runner) openCodeSigner() logins.Signer { return d.logins.OpenCodeSigner() }

// ensureLogin holds a run until the harness is signed in on this machine by its own device sign-in; the code waits
// in the Inbox and what the CLI writes stays here.
// Only stopping the run gives up; ErrNoDevice says the harness cannot sign in here at all.
func (r *run) ensureLogin(ctx context.Context, s logins.Signer) error {
	if s.Bin == "" {
		return errors.New(s.Harness + " is not installed on this computer")
	}
	for {
		ok, err := s.SignedIn(ctx)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if err := r.waitSignIn(ctx, s.Harness, r.d.logins.For(s)); err != nil {
			return err
		}
	}
}

func (r *run) waitSignIn(ctx context.Context, name string, f *logins.SignIn) error {
	f.Wait(1)
	defer f.Wait(-1)
	select {
	case <-f.Ready():
	case <-r.halt:
		return errors.New("stopped")
	}
	if dv := f.Code(); dv.Code != "" {
		r.d.logins.Report(ctx, &pb.LoginReport{Harness: name, Run: r.id, Code: dv.Code, Url: dv.URL, ExpiresMs: dv.Expires.UnixMilli()})
	}
	select {
	case <-f.Done():
	case <-r.halt:
		return errors.New("stopped")
	}
	if errors.Is(f.Err(), harness.ErrNoDevice) {
		return f.Err()
	}
	if f.Err() != nil {
		select {
		case <-time.After(2 * time.Second):
		case <-r.halt:
			return errors.New("stopped")
		}
	}
	return nil
}

// leased is what a run takes from a lease: for an agent, never a variable that would sign it in. The broker stores no
// model key and sends none; should a secret of that name come all the same, the agent runs on this computer's own
// sign-in or key and not on it. A script has no agent to sign in and takes what its schedule named.
func leased(env map[string]string, harness string) map[string]string {
	out := map[string]string{}
	for k, v := range env {
		if harness == "script" || !modelkeys.Is(k) {
			out[k] = v
		}
	}
	return out
}

// machineName is this computer as the person named it.
func (r *run) machineName() string {
	if n := r.a.Run.GetMachineName(); n != "" {
		return n
	}
	return "this computer"
}

// noKey is why a run that needs a provider's key cannot start here, with what to do about it.
func (r *run) noKey(provider, variable string) error {
	return fmt.Errorf("No %s key on %s: set %s in the daemon's environment", provider, r.machineName(), variable) //nolint:staticcheck // ST1005: shown to the person as it is, a sentence of its own
}

// useKey gives the harness a provider key from the daemon's own environment, and notes the run is on a key.
func (r *run) useKey(env map[string]string, variable string) bool {
	k := os.Getenv(variable)
	if k == "" {
		return false
	}
	env[variable] = k
	r.mu.Lock()
	r.known = append(r.known, []byte(k))
	r.mu.Unlock()
	r.login = "api_key"
	return true
}

// signIn settles what the run's agent runs on, which is always this computer's own: the CLI's sign-in here, a
// provider key from the daemon's environment, or the CLI's device sign-in raised in the Inbox and kept here. The
// broker sends none of them. It sets the harness's home and r.login (subscription, or api_key on a key).
func (r *run) signIn(ctx context.Context, env map[string]string, spec *harness.Spec) error {
	h := r.a.Run.Harness
	switch h {
	case "claude-code":
		// The machine's own config folder and sign-in. The CLI inherits the daemon's environment, so a key or a token
		// set there (ANTHROPIC_API_KEY, CLAUDE_CODE_OAUTH_TOKEN) reaches it without the daemon touching it.
		if _, kind := logins.ClaudeOn(); kind == "api_key" {
			r.login = "api_key"
		}
		if spec.Resume != "" {
			carryClaudeSession(machineClaudeDir(), []string{r.d.home("claude-code")}, spec.Cwd, spec.Resume)
		}
		// One memory for the project, in the broker: Claude Code's own per-machine memory stays off.
		env["CLAUDE_CODE_DISABLE_AUTO_MEMORY"] = "1"
	case "computer-use":
		if !r.useKey(env, "ANTHROPIC_API_KEY") {
			return r.noKey("Anthropic", "ANTHROPIC_API_KEY")
		}
	case "codex":
		s := r.d.codexSigner()
		spec.HomeDir = s.Home
		if in, _ := signedIn(ctx, s); in {
			return nil
		}
		if r.useKey(env, codex.KeyEnv) {
			spec.HomeDir = r.d.home("codex-key")
			return nil
		}
		return r.ensureLogin(ctx, s)
	case "gemini-cli":
		spec.HomeDir = r.d.home(h)
		if !r.useKey(env, "GEMINI_API_KEY") {
			return r.noKey("Gemini", "GEMINI_API_KEY")
		}
	case "grok-build":
		s := r.d.grokSigner()
		spec.HomeDir = s.Home
		if in, _ := signedIn(ctx, s); in || r.useKey(env, "XAI_API_KEY") {
			return nil
		}
		return r.ensureLogin(ctx, s)
	case "opencode":
		spec.HomeDir = r.d.home(h)
		return r.openCodeSignIn(ctx, env)
	}
	return nil
}

func signedIn(ctx context.Context, s logins.Signer) (bool, error) {
	if s.Bin == "" {
		return false, nil
	}
	return s.SignedIn(ctx)
}

// openCodeSignIn: OpenCode takes any provider, named by the model ("openrouter/…"). An OpenAI model runs on the
// ChatGPT sign-in OpenCode keeps on this machine, raised in the Inbox when it is not there yet; where that sign-in
// cannot work, on OPENAI_API_KEY from the daemon's environment. Any other provider runs on that provider's key from
// the daemon's environment,
// which the adapter writes to a file only the agent reads. OpenCode's free models need nothing.
func (r *run) openCodeSignIn(ctx context.Context, env map[string]string) error {
	provider, _, _ := strings.Cut(r.a.Run.Model, "/")
	if r.a.Run.Model == "" {
		// The CLI's own default model: every key this computer has, and the CLI picks.
		for v := range logins.KeyEnv("opencode") {
			r.useKey(env, v)
		}
		return nil
	}
	variable := modelkeys.ByProvider[provider]
	switch {
	case provider == "opencode" || variable == "":
		// A free model, or a provider this daemon knows no key variable for: the CLI says what it lacks.
		return nil
	case provider != "openai":
		if !r.useKey(env, variable) {
			return r.noKey(provider, variable)
		}
		return nil
	}
	s := r.d.openCodeSigner()
	if in, _ := signedIn(ctx, s); in {
		return nil
	}
	unavailable := filepath.Join(s.Home, "chatgpt-unavailable")
	if _, err := os.Stat(unavailable); err != nil {
		err := r.ensureLogin(ctx, s)
		if err == nil || !errors.Is(err, harness.ErrNoDevice) {
			return err
		}
		// The ChatGPT sign-in cannot work here (this OpenCode has no device flow): remembered, so nobody is asked
		// again, and the run takes the key this computer has.
		r.d.log.Warn("opencode chatgpt sign-in unavailable", "err", err)
		_ = os.MkdirAll(s.Home, 0o700)
		_ = os.WriteFile(unavailable, []byte(err.Error()), 0o600)
	}
	if r.useKey(env, variable) {
		return nil
	}
	return r.noKey(provider, variable)
}
