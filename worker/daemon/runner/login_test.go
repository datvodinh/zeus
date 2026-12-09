package runner

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/logins"
)

func TestLeasedLeavesOutModelKeysExceptForAScript(t *testing.T) {
	t.Parallel()
	env := map[string]string{
		"STRIPE_KEY": "sk_1", "ANTHROPIC_API_KEY": "k1", "OPENAI_API_KEY": "k2", "CLAUDE_CODE_OAUTH_TOKEN": "t", "GEMINI_API_KEY": "k3", "EMPTY": "",
	}
	plain := map[string]string{"STRIPE_KEY": "sk_1", "EMPTY": ""}
	for _, h := range []string{"claude-code", "codex", "opencode", "computer-use", ""} {
		if got := leased(env, h); !maps.Equal(got, plain) {
			t.Errorf("%q takes %v from a lease, want %v", h, got, plain)
		}
	}
	if got := leased(env, "script"); !maps.Equal(got, env) {
		t.Errorf("a script takes %v, want everything its schedule named", got)
	}
	if got := leased(nil, "codex"); got == nil || len(got) != 0 {
		t.Errorf("leased(nil) = %v", got)
	}
}

func TestNoKeySaysWhichVariableToSetOnWhichComputer(t *testing.T) {
	t.Parallel()
	r := newRun(&Runner{runs: map[string]*run{}}, assigned("r1", "gemini-cli"))
	if got := r.noKey("Gemini", "GEMINI_API_KEY").Error(); got != "No Gemini key on this computer: set GEMINI_API_KEY in the daemon's environment" {
		t.Errorf("noKey = %q", got)
	}
	r.a.Run.MachineName = "studio"
	if got := r.noKey("Gemini", "GEMINI_API_KEY").Error(); got != "No Gemini key on studio: set GEMINI_API_KEY in the daemon's environment" {
		t.Errorf("noKey = %q", got)
	}
}

// keyless clears every provider key from this test's environment.
func keyless(t *testing.T) {
	t.Helper()
	for _, v := range []string{
		"ANTHROPIC_API_KEY", "OPENAI_API_KEY", "OPENROUTER_API_KEY", "GOOGLE_GENERATIVE_AI_API_KEY", "XAI_API_KEY", "GROQ_API_KEY",
		"DEEPSEEK_API_KEY", "MISTRAL_API_KEY", "OPENCODE_API_KEY", "GEMINI_API_KEY", "CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_BASE_URL",
	} {
		t.Setenv(v, "")
	}
}

func TestUseKeyGivesTheDaemonsKeyAndKeepsItOutOfCheckpoints(t *testing.T) {
	keyless(t)
	r := newRun(&Runner{runs: map[string]*run{}}, assigned("r1", "gemini-cli"))
	r.login = "subscription"
	env := map[string]string{}
	if r.useKey(env, "GEMINI_API_KEY") || len(env) != 0 || r.login != "subscription" || len(r.known) != 0 {
		t.Fatalf("with no key set: env %v, login %s", env, r.login)
	}
	t.Setenv("GEMINI_API_KEY", "gm-key-12345678")
	if !r.useKey(env, "GEMINI_API_KEY") || env["GEMINI_API_KEY"] != "gm-key-12345678" || r.login != "api_key" {
		t.Fatalf("with the key set: env %v, login %s", env, r.login)
	}
	if !r.scanner().Text([]byte("token: gm-key-12345678\n")) {
		t.Fatal("a file holding the key would go into a checkpoint")
	}
}

func TestSignInOfAHarnessThatRunsOnAKeyNeedsTheKey(t *testing.T) {
	keyless(t)
	d := newRunner(t, &broker{}, Config{})
	cases := []struct{ harness, variable, want string }{
		{"computer-use", "ANTHROPIC_API_KEY", "No Anthropic key on this computer: set ANTHROPIC_API_KEY in the daemon's environment"},
		{"gemini-cli", "GEMINI_API_KEY", "No Gemini key on this computer: set GEMINI_API_KEY in the daemon's environment"},
	}
	for _, c := range cases {
		r := newRun(d, assigned("r-"+c.harness, c.harness))
		env, spec := map[string]string{}, harness.Spec{}
		if err := r.signIn(t.Context(), env, &spec); err == nil || err.Error() != c.want {
			t.Errorf("%s without a key: %v", c.harness, err)
		}
		t.Setenv(c.variable, "a-key-of-this-computer")
		if err := r.signIn(t.Context(), env, &spec); err != nil || env[c.variable] != "a-key-of-this-computer" || r.login != "api_key" {
			t.Errorf("%s with a key: %v, env %v, login %q", c.harness, err, env, r.login)
		}
		t.Setenv(c.variable, "")
	}
	r := newRun(d, assigned("r-g", "gemini-cli"))
	spec := harness.Spec{}
	_ = r.signIn(t.Context(), map[string]string{}, &spec)
	if spec.HomeDir != filepath.Join(d.cfg.Dir, "homes", "gemini-cli") {
		t.Errorf("gemini's home = %q", spec.HomeDir)
	}
}

func TestSignInOfClaudeCodeUsesTheMachinesOwnSignInAndTurnsItsMemoryOff(t *testing.T) {
	keyless(t)
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	d := newRunner(t, &broker{}, Config{})
	r := newRun(d, assigned("r1", "claude-code"))
	r.login = "subscription"
	env, spec := map[string]string{}, harness.Spec{}
	if err := r.signIn(t.Context(), env, &spec); err != nil {
		t.Fatal(err)
	}
	if env["CLAUDE_CODE_DISABLE_AUTO_MEMORY"] != "1" || spec.HomeDir != "" || r.login != "subscription" {
		t.Errorf("env %v, home %q, login %q", env, spec.HomeDir, r.login)
	}
	if _, has := env["ANTHROPIC_API_KEY"]; has {
		t.Error("the daemon put a key in Claude Code's environment itself")
	}
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test")
	if err := r.signIn(t.Context(), env, &spec); err != nil || r.login != "api_key" {
		t.Errorf("with a key in the daemon's environment: %v, login %q", err, r.login)
	}
}

func TestSignInOfAHarnessWithNoSignInRulesDoesNothing(t *testing.T) {
	t.Parallel()
	d := newRunner(t, &broker{}, Config{})
	r := newRun(d, assigned("r1", "script"))
	env, spec := map[string]string{}, harness.Spec{}
	if err := r.signIn(t.Context(), env, &spec); err != nil || len(env) != 0 || spec.HomeDir != "" {
		t.Errorf("signIn = %v, env %v, home %q", err, env, spec.HomeDir)
	}
}

func TestOpenCodeRunsOnTheKeyOfItsModelsProvider(t *testing.T) {
	keyless(t)
	d := newRunner(t, &broker{}, Config{})
	cases := []struct {
		name, model string
		set         map[string]string
		wantEnv     map[string]string
		wantErr     string
	}{
		{"a free model needs nothing", "opencode/big-pickle", map[string]string{"OPENROUTER_API_KEY": "or-1"}, map[string]string{}, ""},
		{"a provider with no known variable", "bedrock/claude", nil, map[string]string{}, ""},
		{"a provider whose key is here", "openrouter/x/y", map[string]string{"OPENROUTER_API_KEY": "or-1", "GROQ_API_KEY": "gq"}, map[string]string{"OPENROUTER_API_KEY": "or-1"}, ""},
		{"a provider whose key is missing", "groq/llama", map[string]string{"OPENROUTER_API_KEY": "or-1"}, map[string]string{}, "No groq key on this computer: set GROQ_API_KEY in the daemon's environment"},
		{"the default model takes every key here", "", map[string]string{"OPENROUTER_API_KEY": "or-1", "GROQ_API_KEY": "gq"}, map[string]string{"OPENROUTER_API_KEY": "or-1", "GROQ_API_KEY": "gq"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for k, v := range c.set {
				t.Setenv(k, v)
			}
			a := assigned("r1", "opencode")
			a.Run.Model = c.model
			r := newRun(d, a)
			env, spec := map[string]string{}, harness.Spec{}
			err := r.signIn(t.Context(), env, &spec)
			if (err == nil) != (c.wantErr == "") || (err != nil && err.Error() != c.wantErr) {
				t.Fatalf("signIn = %v, want %q", err, c.wantErr)
			}
			if !maps.Equal(env, c.wantEnv) {
				t.Fatalf("env = %v, want %v", env, c.wantEnv)
			}
			if spec.HomeDir != filepath.Join(d.cfg.Dir, "homes", "opencode") {
				t.Fatalf("home = %q", spec.HomeDir)
			}
		})
	}
}

func TestAnOpenAIModelOnOpenCodeFallsBackToTheKeyOnceTheSignInIsKnownNotToWork(t *testing.T) {
	keyless(t)
	d := newRunner(t, &broker{}, Config{})
	home := d.openCodeSigner().Home
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "chatgpt-unavailable"), []byte("no device flow"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := assigned("r1", "opencode")
	a.Run.Model = "openai/gpt-x"
	r := newRun(d, a)
	env := map[string]string{}
	if err := r.openCodeSignIn(t.Context(), env); err == nil || err.Error() != "No openai key on this computer: set OPENAI_API_KEY in the daemon's environment" {
		t.Fatalf("with no key: %v", err)
	}
	t.Setenv("OPENAI_API_KEY", "sk-openai-1")
	if err := r.openCodeSignIn(t.Context(), env); err != nil || env["OPENAI_API_KEY"] != "sk-openai-1" {
		t.Fatalf("with the key: %v, env %v", err, env)
	}
}

func TestEnsureLoginRefusesAHarnessThatIsNotInstalled(t *testing.T) {
	t.Parallel()
	r := newRun(newRunner(t, &broker{}, Config{}), assigned("r1", "codex"))
	err := r.ensureLogin(t.Context(), logins.Signer{Harness: "codex"})
	if err == nil || err.Error() != "codex is not installed on this computer" {
		t.Fatalf("ensureLogin = %v", err)
	}
}

func TestEnsureLoginReturnsAtOnceWhenSignedInAndFailsWhenItCannotTell(t *testing.T) {
	t.Parallel()
	r := newRun(newRunner(t, &broker{}, Config{}), assigned("r1", "codex"))
	calls := 0
	in := logins.Signer{Harness: "codex", Bin: "codex", SignedIn: func(context.Context) (bool, error) { calls++; return true, nil }}
	if err := r.ensureLogin(t.Context(), in); err != nil || calls != 1 {
		t.Fatalf("signed in: %v after %d looks", err, calls)
	}
	want := errors.New("the CLI crashed")
	broken := logins.Signer{Harness: "codex", Bin: "codex", SignedIn: func(context.Context) (bool, error) { return false, want }}
	if err := r.ensureLogin(t.Context(), broken); !errors.Is(err, want) {
		t.Fatalf("a sign-in that cannot be read: %v", err)
	}
}

func TestARunWaitingForASignInGivesUpWhenItIsStopped(t *testing.T) {
	t.Parallel()
	r := newRun(newRunner(t, &broker{}, Config{}), assigned("r1", "codex"))
	started := make(chan struct{})
	s := logins.Signer{
		Harness: "codex-test", Bin: "codex", Home: t.TempDir(),
		SignedIn: func(context.Context) (bool, error) { return false, nil },
		Device: func(ctx context.Context, _ func(harness.Device)) error {
			close(started)
			<-ctx.Done()
			return ctx.Err()
		},
	}
	done := make(chan error, 1)
	go func() { done <- r.ensureLogin(t.Context(), s) }()
	select {
	case <-started:
	case err := <-done:
		t.Fatalf("ensureLogin returned %v before a sign-in started", err)
	case <-time.After(30 * time.Second):
		t.Fatal("no device sign-in was started")
	}
	r.stop("cancelled")
	select {
	case err := <-done:
		if err == nil || err.Error() != "stopped" {
			t.Fatalf("ensureLogin = %v, want stopped", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("a stopped run kept waiting for its sign-in")
	}
}

func TestSignedInIsFalseForAHarnessThatIsNotInstalled(t *testing.T) {
	t.Parallel()
	in, err := signedIn(t.Context(), logins.Signer{SignedIn: func(context.Context) (bool, error) { return true, nil }})
	if in || err != nil {
		t.Fatalf("signedIn with no binary = %v, %v", in, err)
	}
	in, err = signedIn(t.Context(), logins.Signer{Bin: "x", SignedIn: func(context.Context) (bool, error) { return true, nil }})
	if !in || err != nil {
		t.Fatalf("signedIn = %v, %v", in, err)
	}
}
