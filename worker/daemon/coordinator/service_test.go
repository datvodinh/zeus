package coordinator

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestNewFillsTheDefaultsFromItsHome(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	s := New(Config{Home: home}, quiet())
	if s.cfg.WorkDir != filepath.Join(home, "work") || s.cfg.WakeTimeout != 5*time.Minute || s.cfg.Self == "" {
		t.Fatalf("config %+v", s.cfg)
	}
	kept := New(Config{Home: home, WorkDir: "/w", WakeTimeout: time.Second, Self: "/bin/daemon"}, quiet())
	if kept.cfg.WorkDir != "/w" || kept.cfg.WakeTimeout != time.Second || kept.cfg.Self != "/bin/daemon" {
		t.Fatalf("given values were replaced: %+v", kept.cfg)
	}
	if s.Count() != 0 {
		t.Fatalf("%d wakes on a new service", s.Count())
	}
}

func TestHasHomeOnceAHostHasAFolder(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	s := New(Config{Home: home}, quiet())
	if s.HasHome() {
		t.Fatal("a home with nothing in it")
	}
	if err := os.MkdirAll(filepath.Join(home, "homes"), 0o700); err != nil {
		t.Fatal(err)
	}
	if s.HasHome() {
		t.Fatal("an empty homes folder is no host")
	}
	if err := os.MkdirAll(filepath.Join(home, "homes", "opencode"), 0o700); err != nil {
		t.Fatal(err)
	}
	if !s.HasHome() {
		t.Fatal("a host's folder is there")
	}
}

func TestWakePrompt(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		w    *pb.Wake
		want string
	}{
		{"an event with context", &pb.Wake{Kind: "chat.message", Envelope: `{"text":"hi"}`, ContextPack: "threads: none"}, "Project context:\nthreads: none\n\nNew event (chat.message):\n{\"text\":\"hi\"}"},
		{"an event alone", &pb.Wake{Kind: "thread.idle", Envelope: `{"thread":"t1"}`}, "New event (thread.idle):\n{\"thread\":\"t1\"}"},
		{"an envelope that is plain text goes as it is", &pb.Wake{Kind: "chat.message", Envelope: "just words"}, "just words"},
		{"a truncated envelope goes as it is", &pb.Wake{Kind: "chat.message", Envelope: `{"text":"hi`}, `{"text":"hi`},
		{"a JSON list is not an event", &pb.Wake{Kind: "k", Envelope: `[1]`}, `[1]`},
		{"nothing", &pb.Wake{}, ""},
	}
	for _, c := range cases {
		if got := wakePrompt(c.w); got != c.want {
			t.Errorf("%s: prompt %q, want %q", c.name, got, c.want)
		}
	}
	big := strings.Repeat("x", 4<<20)
	if got := wakePrompt(&pb.Wake{Envelope: big, ContextPack: big}); len(got) < 8<<20 {
		t.Fatalf("an oversized wake was cut to %d bytes", len(got))
	}
}

const chatGPTSignedIn = `{"openai":{"type":"oauth"}}`

func TestHostLoginSettlesWhatEachHostRunsOn(t *testing.T) {
	cases := []struct {
		name           string
		harness, model string
		env            map[string]string
		signedIn       bool
		wantEnv        string // the one variable the host gets, "" for none
		wantHome       bool
		wantErr        string
	}{
		{name: "claude code runs on the computer's own sign-in", harness: "claude-code"},
		{name: "codex too", harness: "codex", env: map[string]string{"OPENAI_API_KEY": "sk"}},
		{name: "gemini needs its key", harness: "gemini-cli", wantErr: "GEMINI_API_KEY"},
		{name: "gemini with its key", harness: "gemini-cli", env: map[string]string{"GEMINI_API_KEY": "g"}, wantEnv: "GEMINI_API_KEY"},
		{name: "opencode's free models need nothing", harness: "opencode", model: "opencode/big-pickle", wantHome: true},
		{name: "opencode on ChatGPT, signed in", harness: "opencode", model: "openai/gpt-5", signedIn: true, wantHome: true},
		{name: "opencode on ChatGPT, signed in, takes no key", harness: "opencode", model: "openai/gpt-5", signedIn: true, env: map[string]string{"OPENAI_API_KEY": "sk"}, wantHome: true},
		{name: "opencode on a provider with a key", harness: "opencode", model: "openrouter/x/y", env: map[string]string{"OPENROUTER_API_KEY": "or"}, wantEnv: "OPENROUTER_API_KEY", wantHome: true},
		{name: "opencode on a provider with no key", harness: "opencode", model: "anthropic/claude", wantHome: true, wantErr: "ANTHROPIC_API_KEY"},
		{name: "opencode on a provider this daemon knows no key for", harness: "opencode", model: "llamafarm/big", wantHome: true, wantErr: "no login for llamafarm/big"},
		{name: "opencode with no model", harness: "opencode", wantHome: true, wantErr: "no login for"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			noKeys(t)
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			home := t.TempDir()
			s := New(Config{Home: home}, quiet())
			hostHome := filepath.Join(home, "homes", c.harness)
			if c.signedIn {
				write(t, filepath.Join(hostHome, "data", "opencode", "auth.json"), chatGPTSignedIn)
			}
			env, gotHome, err := s.hostLogin(context.Background(), nil, "w1", &pb.CoordinatorHost{Harness: c.harness, Model: c.model})
			if c.wantErr == "" && err != nil || c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)) {
				t.Fatalf("err %v, want %q", err, c.wantErr)
			}
			if c.wantHome != (gotHome == hostHome) || !c.wantHome && gotHome != "" {
				t.Fatalf("home %q", gotHome)
			}
			if err != nil {
				return
			}
			if c.wantEnv == "" && len(env) != 0 || c.wantEnv != "" && (len(env) != 1 || env[c.wantEnv] != c.env[c.wantEnv]) {
				t.Fatalf("env has %d variables, want only %q", len(env), c.wantEnv)
			}
		})
	}
}

func TestOpenCodeOnChatGPTNotSignedInTakesTheKeyAndStartsTheSignInOnce(t *testing.T) {
	noKeys(t)
	t.Setenv("OPENAI_API_KEY", "sk-openai")
	home := t.TempDir()
	conn, b := connect(t, nil)
	// No OpenCode here: the sign-in cannot start, which is remembered so nobody is asked again.
	s := New(Config{Home: home, HarnessBins: map[string]string{"opencode": filepath.Join(home, "no-opencode")}}, quiet())
	host := &pb.CoordinatorHost{Harness: "opencode", Model: "openai/gpt-5"}
	env, _, err := s.hostLogin(context.Background(), conn, "wake-1", host)
	if err != nil || env["OPENAI_API_KEY"] != "sk-openai" {
		t.Fatalf("env %d variables, err %v", len(env), err)
	}
	unavailable := filepath.Join(home, "homes", "opencode", "chatgpt-unavailable")
	eventually(t, "the sign-in to be marked unavailable", func() bool {
		_, err := os.Stat(unavailable)
		return err == nil
	})
	eventually(t, "the sign-in's end to be reported", func() bool { return len(b.all()) == 1 })
	r := b.all()[0].GetLoginReport()
	if r == nil || r.Harness != "opencode" || r.Run != "wake-1" || !r.Done || r.Ok {
		t.Fatalf("report %v", b.all()[0])
	}
	eventually(t, "the sign-in to end", func() bool {
		s.signMu.Lock()
		defer s.signMu.Unlock()
		return !s.signing
	})
	if _, _, err := s.hostLogin(context.Background(), conn, "wake-2", host); err != nil {
		t.Fatal(err)
	}
	s.signMu.Lock()
	signing := s.signing
	s.signMu.Unlock()
	if signing || len(b.all()) != 1 {
		t.Fatalf("a sign-in that cannot work was started again (signing %v, %d reports)", signing, len(b.all()))
	}
}

func TestOpenCodeOnChatGPTWithNeitherSignInNorKeyIsNoLogin(t *testing.T) {
	noKeys(t)
	home := t.TempDir()
	write(t, filepath.Join(home, "homes", "opencode", "chatgpt-unavailable"), "no device flow")
	s := New(Config{Home: home}, quiet())
	_, _, err := s.hostLogin(context.Background(), nil, "w", &pb.CoordinatorHost{Harness: "opencode", Model: "openai/gpt-5"})
	if err == nil || !strings.Contains(err.Error(), "OPENAI_API_KEY") {
		t.Fatalf("err %v", err)
	}
}
