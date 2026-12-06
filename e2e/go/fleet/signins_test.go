package fleet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// A computer says which of its agents are signed in on it: by its CLI's own sign-in, by a key in the daemon's
// environment, or not at all. The broker shows that and holds nothing of the sign-in. A sign-in made on the computer
// later shows up by itself.
func TestAComputerSaysWhichAgentsAreSignedInOnIt(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	claude := t.TempDir()
	// Whatever keys the person running the tests has, this daemon has one: Gemini's.
	env := []string{
		"CLAUDE_CONFIG_DIR=" + claude, "CLAUDE_CODE_OAUTH_TOKEN=", "GEMINI_API_KEY=test-gemini-key-0001", "ANTHROPIC_API_KEY=", "OPENAI_API_KEY=",
		"OPENROUTER_API_KEY=", "GOOGLE_GENERATIVE_AI_API_KEY=", "XAI_API_KEY=", "GROQ_API_KEY=", "DEEPSEEK_API_KEY=", "MISTRAL_API_KEY=", "OPENCODE_API_KEY=",
	}
	b.Pair(app, stack.MachineOpts{Name: "linux-02", Role: "code", ExtraEnv: env, Args: []string{"-signin-look", "1s"}})
	signIns := func() map[string]*pb.MachineSignIn {
		out := map[string]*pb.MachineSignIn{}
		for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			if mc.Name == "linux-02" {
				for _, s := range mc.SignIns {
					out[s.Harness] = s
				}
			}
		}
		return out
	}
	stack.Eventually(t, 20*time.Second, "linux-02 says its sign-ins", func() bool { return len(signIns()) > 0 })
	got := signIns()
	want := map[string][2]string{
		// The stand-in Codex is signed in; Claude Code keeps its sign-in where the daemon cannot look.
		"codex": {"yes", "subscription"}, "claude-code": {"unknown", ""}, "gemini-cli": {"yes", "api_key"},
		"grok-build": {"no", ""}, "opencode": {"no", ""},
	}
	for h, w := range want {
		if s := got[h]; s.GetState() != w[0] || s.GetKind() != w[1] {
			t.Fatalf("%s: %v, want state %q kind %q (all: %v)", h, s, w[0], w[1], got)
		}
	}

	// You sign Claude Code in on the computer: the page says so without anything else happening.
	if err := os.WriteFile(filepath.Join(claude, ".credentials.json"), []byte(`{"claudeAiOauth":{"accessToken":"sk-ant-oat01-on-the-computer"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 20*time.Second, "Claude Code signed in on linux-02", func() bool {
		s := signIns()["claude-code"]
		return s.GetState() == "yes" && s.GetKind() == "subscription"
	})
	// Nothing of the sign-in or the key is in what the broker stores.
	facts := strings.Join(b.Strings(`SELECT facts::text FROM machines`), " ")
	for _, secret := range []string{"sk-ant-oat01-on-the-computer", "test-gemini-key-0001"} {
		if strings.Contains(facts, secret) {
			t.Fatalf("the broker's row holds %q", secret)
		}
	}
}
