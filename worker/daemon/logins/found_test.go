package logins

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestClaudeOnPicksAKeyBeforeATokenBeforeTheConfigFolder(t *testing.T) {
	cases := []struct {
		name               string
		key, token, creds  string
		wantState, wantHow string
	}{
		{name: "nothing shows", wantState: "unknown"},
		{name: "an empty credentials file is no sign-in", creds: "empty", wantState: "unknown"},
		{name: "the config folder's sign-in", creds: "full", wantState: "yes", wantHow: "subscription"},
		{name: "a token", token: "tok", wantState: "yes", wantHow: "subscription"},
		{name: "a key wins over a token and a sign-in", key: "sk", token: "tok", creds: "full", wantState: "yes", wantHow: "api_key"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			home := bare(t)
			t.Setenv("ANTHROPIC_API_KEY", c.key)
			t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", c.token)
			switch c.creds {
			case "empty":
				write(t, filepath.Join(home, "claude", ".credentials.json"), "")
			case "full":
				write(t, filepath.Join(home, "claude", ".credentials.json"), `{"claudeAiOauth":{}}`)
			}
			state, kind := ClaudeOn()
			if state != c.wantState || kind != c.wantHow {
				t.Fatalf("ClaudeOn = %q, %q; want %q, %q", state, kind, c.wantState, c.wantHow)
			}
		})
	}
}

func TestClaudeOnFallsBackToTheHomeFolderWithoutAConfigDir(t *testing.T) {
	home := bare(t)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	write(t, filepath.Join(home, ".claude", ".credentials.json"), `{"claudeAiOauth":{}}`)
	if state, kind := ClaudeOn(); state != "yes" || kind != "subscription" {
		t.Fatalf("ClaudeOn = %q, %q", state, kind)
	}
}

func TestKeyEnvHoldsOnlyTheHarnessOwnVariablesThatAreSet(t *testing.T) {
	bare(t)
	t.Setenv("OPENAI_API_KEY", "sk-openai")
	t.Setenv("XAI_API_KEY", "xai-key")
	t.Setenv("GEMINI_API_KEY", "gem")
	if got := KeyEnv("codex"); len(got) != 1 || got["OPENAI_API_KEY"] != "sk-openai" {
		t.Fatalf("codex: %v", got)
	}
	if got := KeyEnv("opencode"); len(got) != 2 || got["OPENAI_API_KEY"] != "sk-openai" || got["XAI_API_KEY"] != "xai-key" {
		t.Fatalf("opencode: %v", got)
	}
	if got := KeyEnv("claude-code"); len(got) != 0 {
		t.Fatalf("claude-code: %v", got)
	}
	if got := KeyEnv("no-such-harness"); len(got) != 0 {
		t.Fatalf("unknown harness: %v", got)
	}
	if !HasKey("codex") || HasKey("claude-code") {
		t.Fatalf("HasKey: codex %v, claude-code %v", HasKey("codex"), HasKey("claude-code"))
	}
}

const (
	openCodeOAuth = `{"openai":{"type":"oauth","access":"opaque","accountId":"acc"}}`
	grokSignedIn  = `{"xai":{"key":"k","refresh_token":"r","email":"me@example.com"}}`
)

func TestFoundSaysHowEachHarnessIsSignedInHere(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	idTok := func(t *testing.T) string {
		return jwt(t, map[string]any{"email": "dev@example.com", "https://api.openai.com/auth": map[string]any{"chatgpt_plan_type": "plus"}})
	}
	cases := []struct {
		name, harness string
		codexCLI      string // "", "in", "out" (the fake's answer) or "missing"
		setup         func(t *testing.T, home, dir string)
		want          *pb.MachineSignIn
	}{
		{name: "claude: nothing shows, the keychain may hold it", harness: "claude-code", want: &pb.MachineSignIn{State: "unknown"}},
		{
			name: "claude: a key", harness: "claude-code",
			setup: func(t *testing.T, _, _ string) { t.Setenv("ANTHROPIC_API_KEY", "sk") },
			want:  &pb.MachineSignIn{State: "yes", Kind: "api_key"},
		},
		{
			name: "codex: the daemon's own home, with the account from its file", harness: "codex", codexCLI: "missing",
			setup: func(t *testing.T, _, dir string) {
				write(t, filepath.Join(dir, "homes", "codex", "auth.json"), `{"tokens":{"id_token":"`+idTok(t)+`"}}`)
			},
			want: &pb.MachineSignIn{State: "yes", Kind: "subscription", Account: "dev@example.com", Plan: "plus"},
		},
		{
			name: "codex: the machine's own sign-in", harness: "codex", codexCLI: "missing",
			setup: func(t *testing.T, home, _ string) {
				write(t, filepath.Join(home, "machine-codex", "auth.json"), `{"tokens":{}}`)
			},
			want: &pb.MachineSignIn{State: "yes", Kind: "subscription"},
		},
		{name: "codex: no file, the CLI says signed in", harness: "codex", codexCLI: "in", want: &pb.MachineSignIn{State: "yes", Kind: "subscription"}},
		{name: "codex: no file, the CLI says signed out", harness: "codex", codexCLI: "out", want: &pb.MachineSignIn{State: "no"}},
		{
			name: "codex: signed out with a key", harness: "codex", codexCLI: "out",
			setup: func(t *testing.T, _, _ string) { t.Setenv("OPENAI_API_KEY", "sk") },
			want:  &pb.MachineSignIn{State: "yes", Kind: "api_key"},
		},
		{name: "codex: a CLI that cannot be asked", harness: "codex", codexCLI: "missing", want: &pb.MachineSignIn{State: "unknown"}},
		{
			name: "opencode: its ChatGPT sign-in", harness: "opencode",
			setup: func(t *testing.T, _, dir string) {
				write(t, filepath.Join(dir, "homes", "opencode", "data", "opencode", "auth.json"), openCodeOAuth)
			},
			want: &pb.MachineSignIn{State: "yes", Kind: "subscription"},
		},
		{
			name: "opencode: the coordinator's own sign-in", harness: "opencode",
			setup: func(t *testing.T, _, dir string) {
				write(t, filepath.Join(dir, "coordinator", "homes", "opencode", "data", "opencode", "auth.json"), openCodeOAuth)
			},
			want: &pb.MachineSignIn{State: "yes", Kind: "subscription"},
		},
		{
			name: "opencode: a provider key only", harness: "opencode",
			setup: func(t *testing.T, _, _ string) { t.Setenv("OPENROUTER_API_KEY", "or") },
			want:  &pb.MachineSignIn{State: "yes", Kind: "api_key"},
		},
		{name: "opencode: nothing", harness: "opencode", want: &pb.MachineSignIn{State: "no"}},
		{
			name: "opencode: an api entry in its file is not the ChatGPT sign-in", harness: "opencode",
			setup: func(t *testing.T, _, dir string) {
				write(t, filepath.Join(dir, "homes", "opencode", "data", "opencode", "auth.json"), `{"openai":{"type":"api"}}`)
			},
			want: &pb.MachineSignIn{State: "no"},
		},
		{
			name: "grok: its sign-in, with the account from its file", harness: "grok-build",
			setup: func(t *testing.T, _, dir string) {
				write(t, filepath.Join(dir, "homes", "grok-build", "auth.json"), grokSignedIn)
			},
			want: &pb.MachineSignIn{State: "yes", Kind: "subscription", Account: "me@example.com"},
		},
		{
			name: "grok: a file with a key but no refresh token is no sign-in", harness: "grok-build",
			setup: func(t *testing.T, _, dir string) {
				write(t, filepath.Join(dir, "homes", "grok-build", "auth.json"), `{"xai":{"key":"k"}}`)
			},
			want: &pb.MachineSignIn{State: "no"},
		},
		{
			name: "grok: a malformed file is no sign-in", harness: "grok-build",
			setup: func(t *testing.T, _, dir string) {
				write(t, filepath.Join(dir, "homes", "grok-build", "auth.json"), `{"xai":{"key":`)
			},
			want: &pb.MachineSignIn{State: "no"},
		},
		{
			name: "grok: a key", harness: "grok-build",
			setup: func(t *testing.T, _, _ string) { t.Setenv("XAI_API_KEY", "xai") },
			want:  &pb.MachineSignIn{State: "yes", Kind: "api_key"},
		},
		{name: "gemini: nothing", harness: "gemini-cli", want: &pb.MachineSignIn{State: "no"}},
		{
			name: "gemini: a key", harness: "gemini-cli",
			setup: func(t *testing.T, _, _ string) { t.Setenv("GEMINI_API_KEY", "g") },
			want:  &pb.MachineSignIn{State: "yes", Kind: "api_key"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			home := bare(t)
			bins := map[string]string{}
			switch c.codexCLI {
			case "in", "out":
				bins["codex"] = self
				t.Setenv(fakeCodexEnv, c.codexCLI)
			case "missing":
				bins["codex"] = filepath.Join(home, "no-codex-here")
			}
			d, _, dir := service(t, bins)
			if c.setup != nil {
				c.setup(t, home, dir)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			got := d.found(ctx, c.harness)
			if got.Harness != c.harness || got.State != c.want.State || got.Kind != c.want.Kind || got.Account != c.want.Account || got.Plan != c.want.Plan {
				t.Fatalf("found %v, want %v", got, c.want)
			}
		})
	}
}

func TestWatchFoundPublishesSortedSignInsAndSaysWhenTheyChange(t *testing.T) {
	bare(t)
	d, _, dir := service(t, nil)
	if d.Found() != nil {
		t.Fatal("Found before the first look should be nil")
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		d.WatchFound(ctx, []string{"opencode", "script", "grok-build", "gemini-cli"}, 10*time.Millisecond)
	}()
	wait := func(what string) {
		t.Helper()
		select {
		case <-d.FoundChanged():
		case <-time.After(10 * time.Second):
			t.Fatalf("no change signalled: %s", what)
		}
	}
	wait("first look")
	first := d.Found()
	var names []string
	for _, s := range first.SignIns {
		names = append(names, s.Harness+"="+s.State)
	}
	want := []string{"gemini-cli=no", "grok-build=no", "opencode=no"}
	if len(names) != len(want) || names[0] != want[0] || names[1] != want[1] || names[2] != want[2] {
		t.Fatalf("found %v, want %v (sorted, without harnesses that have no sign-in)", names, want)
	}
	write(t, filepath.Join(dir, "homes", "grok-build", "auth.json"), grokSignedIn)
	wait("grok signed in")
	if got := d.Found().SignIns[1]; got.Harness != "grok-build" || got.State != "yes" || got.Account != "me@example.com" {
		t.Fatalf("after the sign-in: %v", got)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("WatchFound did not end with its context")
	}
}
