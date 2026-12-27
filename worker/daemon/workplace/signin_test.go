package workplace

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/coordinator"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/link/linktest"
	"example.com/app/worker/daemon/logins"
)

func TestNoKeySaysWhichVariableToSetOnWhichComputer(t *testing.T) {
	t.Parallel()
	p := (&Places{}).Open(assigned("r1", "gemini-cli"), Stream{})
	if got := p.noKey("Gemini", "GEMINI_API_KEY").Error(); got != "No Gemini key on this machine: set GEMINI_API_KEY in the daemon's environment" {
		t.Errorf("noKey = %q", got)
	}
	p.a.Run.MachineName = "studio"
	if got := p.noKey("Gemini", "GEMINI_API_KEY").Error(); got != "No Gemini key on studio: set GEMINI_API_KEY in the daemon's environment" {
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

func TestSignInOfAHarnessThatRunsOnAKeyNeedsTheKey(t *testing.T) {
	keyless(t)
	d := newPlaces(t, &linktest.Broker{}, Config{})
	cases := []struct{ harness, variable, want string }{
		{"computer-use", "ANTHROPIC_API_KEY", "No Anthropic key on this machine: set ANTHROPIC_API_KEY in the daemon's environment"},
		{"gemini-cli", "GEMINI_API_KEY", "No Gemini key on this machine: set GEMINI_API_KEY in the daemon's environment"},
	}
	for _, c := range cases {
		p := d.Open(assigned("r-"+c.harness, c.harness), Stream{})
		env := map[string]string{}
		if _, err := p.signIn(t.Context(), env, p.a.Run.Model, ""); err == nil || err.Error() != c.want {
			t.Errorf("%s without a key: %v", c.harness, err)
		}
		t.Setenv(c.variable, "a-key-of-this-computer")
		if _, err := p.signIn(t.Context(), env, p.a.Run.Model, ""); err != nil || env[c.variable] != "a-key-of-this-computer" || p.Login() != "api_key" {
			t.Errorf("%s with a key: %v, env %v, login %q", c.harness, err, env, p.Login())
		}
		t.Setenv(c.variable, "")
	}
	t.Setenv("GEMINI_API_KEY", "a-key-of-this-computer")
	home, err := d.Open(assigned("r-g", "gemini-cli"), Stream{}).signIn(t.Context(), map[string]string{}, "", "")
	if err != nil || home != filepath.Join(d.cfg.Dir, "homes", "gemini-cli") {
		t.Errorf("gemini's home = %q, %v", home, err)
	}
}

func TestOpenCodeRunsOnTheKeyOfItsModelsProvider(t *testing.T) {
	keyless(t)
	d := newPlaces(t, &linktest.Broker{}, Config{})
	cases := []struct {
		name, model string
		set         map[string]string
		wantEnv     map[string]string
		wantErr     string
	}{
		{"a free model needs nothing", "opencode/big-pickle", map[string]string{"OPENROUTER_API_KEY": "or-1"}, map[string]string{}, ""},
		{"a provider with no known variable", "bedrock/claude", nil, map[string]string{}, ""},
		{"a provider whose key is here", "openrouter/x/y", map[string]string{"OPENROUTER_API_KEY": "or-1", "GROQ_API_KEY": "gq"}, map[string]string{"OPENROUTER_API_KEY": "or-1"}, ""},
		{"a provider whose key is missing", "groq/llama", map[string]string{"OPENROUTER_API_KEY": "or-1"}, map[string]string{}, "No groq key on this machine: set GROQ_API_KEY in the daemon's environment"},
		{"the default model takes every key here", "", map[string]string{"OPENROUTER_API_KEY": "or-1", "GROQ_API_KEY": "gq"}, map[string]string{"OPENROUTER_API_KEY": "or-1", "GROQ_API_KEY": "gq"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for k, v := range c.set {
				t.Setenv(k, v)
			}
			a := assigned("r1", "opencode")
			a.Run.Model = c.model
			p := d.Open(a, Stream{})
			env := map[string]string{}
			home, err := p.signIn(t.Context(), env, p.a.Run.Model, "")
			if (err == nil) != (c.wantErr == "") || (err != nil && err.Error() != c.wantErr) {
				t.Fatalf("signIn = %v, want %q", err, c.wantErr)
			}
			if !maps.Equal(env, c.wantEnv) {
				t.Fatalf("env = %v, want %v", env, c.wantEnv)
			}
			if home != filepath.Join(d.cfg.Dir, "homes", "opencode") {
				t.Fatalf("home = %q", home)
			}
		})
	}
}

func TestAnOpenAIModelOnOpenCodeFallsBackToTheKeyOnceTheSignInIsKnownNotToWork(t *testing.T) {
	keyless(t)
	d := newPlaces(t, &linktest.Broker{}, Config{})
	home := d.logins.OpenCodeSigner().Home
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "chatgpt-unavailable"), []byte("no device flow"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := assigned("r1", "opencode")
	a.Run.Model = "openai/gpt-x"
	p := d.Open(a, Stream{})
	env := map[string]string{}
	if err := p.openCodeSignIn(t.Context(), env, p.a.Run.Model); err == nil || err.Error() != "No openai key on this machine: set OPENAI_API_KEY in the daemon's environment" {
		t.Fatalf("with no key: %v", err)
	}
	t.Setenv("OPENAI_API_KEY", "sk-openai-1")
	if err := p.openCodeSignIn(t.Context(), env, p.a.Run.Model); err != nil || env["OPENAI_API_KEY"] != "sk-openai-1" {
		t.Fatalf("with the key: %v, env %v", err, env)
	}
}

// Bug (2026-12-27): a coordinator on Codex did not find the sign-in that the daemon has for every thread. On a key of Claude
// Code it said that it is on a plan. Property: whatever this computer has for one of these agents, a coordinator gets what
// a thread gets. Where a thread waits until somebody signs in, a coordinator says at once that nobody is.
func TestACoordinatorRunsOnWhatAThreadRunsOn(t *testing.T) {
	keyless(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const daemons, persons, key = 1, 2, 4
	machine := t.TempDir()
	t.Setenv("CODEX_HOME", machine)
	t.Setenv("CLAUDE_CONFIG_DIR", machine)
	for harness, variable := range map[string]string{"claude-code": "ANTHROPIC_API_KEY", "codex": "OPENAI_API_KEY", "grok-build": "XAI_API_KEY"} {
		for has := range 8 {
			d := newPlaces(t, &linktest.Broker{}, Config{HarnessBins: map[string]string{harness: self}})
			for bit, home := range map[int]string{daemons: d.logins.Home(harness), persons: machine} {
				auth := filepath.Join(home, "auth.json")
				if err := errors.Join(os.MkdirAll(home, 0o700), os.RemoveAll(auth)); err != nil {
					t.Fatal(err)
				}
				if has&bit == 0 {
					continue
				}
				if err := os.WriteFile(auth, []byte(`{"a sign-in": {"key": "k", "refresh_token": "r"}}`), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			value := ""
			if has&key > 0 {
				value = "a-key-of-this-computer"
			}
			t.Setenv(variable, value)
			a := assigned("cs_p1_1", harness)
			a.Run.MachineName, a.Agent = "studio", &pb.AgentStay{Wake: "wk_1"}
			its, threads := d.Open(a, Stream{}), d.Open(assigned("r1", harness), Stream{})
			got, err := its.Program(t.Context(), "", "", "")
			if has&^persons == 0 && (has == 0 && harness == "codex" || harness == "grok-build") {
				if _, none := errors.AsType[NoLoginError](err); !none || err.Error() != harness+" is not signed in on studio" || len(d.logins.Flights()) > 0 {
					t.Errorf("%s with %03b: %v, and %d sign-ins began", harness, has, err, len(d.logins.Flights()))
				}
				continue
			}
			env := map[string]string{}
			home, signs := threads.signIn(t.Context(), env, "", "")
			if err != nil || signs != nil || got.Home != home || !maps.Equal(got.Env, env) || its.Login() != threads.Login() {
				t.Errorf("%s with %03b: a coordinator has %q, %v and %s (%v), a thread %q, %v and %s (%v)", harness, has, got.Home, got.Env, its.Login(), err, home, env, threads.Login(), signs)
			}
		}
	}
}

func TestACoordinatorOnAProvidersKeySaysSo(t *testing.T) {
	keyless(t)
	t.Setenv("GEMINI_API_KEY", "a-key-of-this-computer")
	t.Setenv("OPENROUTER_API_KEY", "another-one")
	d := newPlaces(t, &linktest.Broker{}, Config{Coordinator: coordinator.New(coordinator.Config{Home: t.TempDir()}, slog.New(slog.DiscardHandler), nil)})
	a := assigned("cs_p1_1", "opencode")
	a.Agent = &pb.AgentStay{Wake: "wk_1"}
	p := d.Open(a, Stream{})
	for _, c := range []struct{ harness, model, on string }{
		{"gemini-cli", "", "api_key"},
		{"opencode", "openrouter/x/y", "api_key"},
		{"opencode", "opencode/big-pickle", "subscription"},
	} {
		a.Run.Harness = c.harness
		if _, err := p.Program(t.Context(), c.model, "", ""); err != nil || p.Login() != c.on {
			t.Errorf("%s with %q is on %s (%v), want %s", c.harness, c.model, p.Login(), err, c.on)
		}
	}
}

func TestEnsureLoginRefusesAHarnessThatIsNotInstalled(t *testing.T) {
	t.Parallel()
	p := newPlaces(t, &linktest.Broker{}, Config{}).Open(assigned("r1", "codex"), Stream{})
	err := p.ensureLogin(t.Context(), logins.Signer{Harness: "codex"})
	if err == nil || err.Error() != "codex is not installed on this machine" {
		t.Fatalf("ensureLogin = %v", err)
	}
}

func TestEnsureLoginReturnsAtOnceWhenSignedInAndFailsWhenItCannotTell(t *testing.T) {
	t.Parallel()
	p := newPlaces(t, &linktest.Broker{}, Config{}).Open(assigned("r1", "codex"), Stream{})
	calls := 0
	in := logins.Signer{Harness: "codex", Bin: "codex", SignedIn: func(context.Context) (bool, error) { calls++; return true, nil }}
	if err := p.ensureLogin(t.Context(), in); err != nil || calls != 1 {
		t.Fatalf("signed in: %v after %d looks", err, calls)
	}
	want := errors.New("the CLI crashed")
	broken := logins.Signer{Harness: "codex", Bin: "codex", SignedIn: func(context.Context) (bool, error) { return false, want }}
	if err := p.ensureLogin(t.Context(), broken); !errors.Is(err, want) {
		t.Fatalf("a sign-in that cannot be read: %v", err)
	}
}

func TestWaitingForASignInEndsWithItsContext(t *testing.T) {
	t.Parallel()
	p := newPlaces(t, &linktest.Broker{}, Config{}).Open(assigned("r1", "codex"), Stream{})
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
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	done := make(chan error, 1)
	go func() { done <- p.ensureLogin(ctx, s) }()
	select {
	case <-started:
	case err := <-done:
		t.Fatalf("ensureLogin returned %v before a sign-in started", err)
	case <-time.After(30 * time.Second):
		t.Fatal("no device sign-in was started")
	}
	stop()
	select {
	case err := <-done:
		if err == nil || err.Error() != "stopped" {
			t.Fatalf("ensureLogin = %v, want stopped", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("it kept waiting for the sign-in")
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
