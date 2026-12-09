package modelkeys

import "testing"

func TestIsKnowsEveryKeyAndSignInVariable(t *testing.T) {
	t.Parallel()
	for harness, vars := range ByHarness {
		for _, v := range vars {
			if !Is(v) {
				t.Errorf("%s runs on %s, which Is does not know", harness, v)
			}
		}
	}
	for provider, v := range ByProvider {
		if !Is(v) {
			t.Errorf("provider %s keeps its key in %s, which Is does not know", provider, v)
		}
	}
	for _, v := range []string{"CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_AUTH_TOKEN", "GOOGLE_API_KEY"} {
		if !Is(v) {
			t.Errorf("%s signs an agent in and Is does not know it", v)
		}
	}
}

func TestIsRefusesOtherVariables(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"", "PATH", "HOME", "anthropic_api_key", "ANTHROPIC_API_KEY ", "GITHUB_TOKEN", "API_KEY"} {
		if Is(v) {
			t.Errorf("%q was taken for a model key", v)
		}
	}
}

func TestEveryProviderKeyIsOneOpenCodeRunsOn(t *testing.T) {
	t.Parallel()
	open := map[string]bool{}
	for _, v := range ByHarness["opencode"] {
		open[v] = true
	}
	for provider, v := range ByProvider {
		if !open[v] {
			t.Errorf("provider %s: %s is not in opencode's list", provider, v)
		}
	}
}

func TestHasReadsOnlyTheHarnessOwnVariables(t *testing.T) {
	for _, vars := range ByHarness {
		for _, v := range vars {
			t.Setenv(v, "")
		}
	}
	if Has("codex") || Has("claude-code") || Has("opencode") {
		t.Fatal("a harness has a key in an empty environment")
	}
	t.Setenv("OPENAI_API_KEY", "k")
	if !Has("codex") || !Has("opencode") {
		t.Fatal("OPENAI_API_KEY is set and codex or opencode has no key")
	}
	if Has("claude-code") || Has("gemini-cli") {
		t.Fatal("another provider's key counted for a harness that cannot run on it")
	}
	if Has("no-such-harness") || Has("") {
		t.Fatal("an unknown harness has a key")
	}
}
