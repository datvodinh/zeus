package coordinator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
			s := New(Config{Home: home}, quiet(), nil)
			hostHome := filepath.Join(home, "homes", c.harness)
			if c.signedIn {
				write(t, filepath.Join(hostHome, "data", "opencode", "auth.json"), chatGPTSignedIn)
			}
			env, gotHome, err := s.Login("w1", &pb.CoordinatorHost{Harness: c.harness, Model: c.model})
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
	l, b := connect(t, nil)
	// No OpenCode here: the sign-in cannot start, which is remembered so nobody is asked again.
	s := New(Config{Home: home, HarnessBins: map[string]string{"opencode": filepath.Join(home, "no-opencode")}}, quiet(), l)
	host := &pb.CoordinatorHost{Harness: "opencode", Model: "openai/gpt-5"}
	env, _, err := s.Login("wake-1", host)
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
	if _, _, err := s.Login("wake-2", host); err != nil {
		t.Fatal(err)
	}
	s.signMu.Lock()
	signing := s.signing
	s.signMu.Unlock()
	if signing || len(b.all()) != 1 {
		t.Fatalf("a sign-in that cannot work was started again (signing %v, %d reports)", signing, len(b.all()))
	}
}

// The apps draw no failure in the chat, so one the coordinator leaves out is one the person never hears of there.
func TestTheBriefHasTheCoordinatorSayEveryFailure(t *testing.T) {
	t.Parallel()
	for _, want := range []string{"(thread.failed) shows nowhere in the chat", "So say it every\n  time", "never the error's", "what you need from them"} {
		if !strings.Contains(Brief, want) {
			t.Errorf("the brief does not say %q", want)
		}
	}
}

func TestTheBriefSendsWorkInAnotherRepositoryToItsProject(t *testing.T) {
	t.Parallel()
	for _, want := range []string{"A project has one repository", "Also reads in the\n  project's settings", "has none yet takes\n  one of its own", "message_project", "New Project, then Code"} {
		if !strings.Contains(Brief, want) {
			t.Errorf("the brief does not say %q", want)
		}
	}
}
