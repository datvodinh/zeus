package acp

import (
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness"
)

func TestModelsFoldsEffortVariantsIntoTheirModel(t *testing.T) {
	t.Parallel()
	a, s, r := newFake(t, "fake")
	s.Cwd, s.Resume = "", "old-session"
	s.MCP = &harness.MCPServer{Name: "agent", Command: "/bin/agent"}
	models, version, err := a.Models(t.Context(), s)
	if err != nil {
		t.Fatalf("Models: %v", err)
	}
	if version != "9.8.7" {
		t.Errorf("version = %q", version)
	}
	var got []string
	for _, m := range models {
		line := m.GetId() + "|" + m.GetProvider() + "|" + m.GetName() + "|" + strings.Join(m.GetEfforts(), ",")
		if m.GetIsDefault() {
			line += "|default:" + m.GetDefaultEffort()
		}
		got = append(got, line)
	}
	want := []string{
		"openai/gpt-x|OpenAI|GPT X|low,high|default:high",
		"solo||solo|",
		"orphan/high|orphan|high|",
		"anthropic/opus|anthropic|Opus|",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("models =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if models[0].GetDescription() != "about openai/gpt-x" {
		t.Errorf("description = %q", models[0].GetDescription())
	}
	if n := len(r.sent(t, "session/load")) + len(r.sent(t, "session/prompt")); n != 0 {
		t.Errorf("listing models loaded a session or sent a prompt (%d calls)", n)
	}
	if got := string(r.sent(t, "session/new")[0].Params); !strings.Contains(got, `"mcpServers":[]`) || strings.Contains(got, `"cwd":""`) {
		t.Errorf("session/new for a list = %s: want a folder of its own and no MCP server", got)
	}
}

func TestModelsOfAnAgentThatListsNoneIsEmptyWithItsVersion(t *testing.T) {
	t.Parallel()
	a, s, _ := newFake(t, "fake", "nomodels")
	models, version, err := a.Models(t.Context(), s)
	if err != nil || models != nil || version != "9.8.7" {
		t.Fatalf("Models = %v, %q, %v", models, version, err)
	}
}

func TestModelsFailsWhenTheSessionCannotOpen(t *testing.T) {
	t.Parallel()
	for _, opt := range []string{"newfail", "initerror", "initcrash"} {
		a, s, _ := newFake(t, "fake", opt)
		done := make(chan error, 1)
		go func() {
			_, _, err := a.Models(t.Context(), s)
			done <- err
		}()
		select {
		case err := <-done:
			if err == nil {
				t.Errorf("%s: Models returned no error", opt)
			}
		case <-time.After(60 * time.Second):
			t.Fatalf("%s: Models never returned", opt)
		}
	}
}

func TestProviderNameSplitsTheMakerFromTheModel(t *testing.T) {
	t.Parallel()
	cases := []struct{ agent, id, name, provider, model string }{
		{"opencode", "openai/gpt-x", "OpenAI/GPT X", "OpenAI", "GPT X"},
		{"opencode", "openai/gpt-x", "GPT X", "openai", "GPT X"},
		{"opencode", "openai/gpt-x", "", "openai", "gpt-x"},
		{"opencode", "big-pickle", "", "", "big-pickle"},
		{"opencode", "big-pickle", "Big Pickle", "", "Big Pickle"},
		{"gemini-cli", "gemini-pro", "", "Google", "gemini-pro"},
		{"gemini-cli", "gemini-pro", "Gemini Pro", "Google", "Gemini Pro"},
		{"grok-build", "grok-code", "", "xAI", "grok-code"},
		{"grok-build", "xai/grok-code", "Grok Code", "xai", "Grok Code"},
		{"opencode", "x", "Trailing/", "", "Trailing/"},
		{"opencode", "", "", "", ""},
	}
	for _, c := range cases {
		if p, n := providerName(c.agent, c.id, c.name); p != c.provider || n != c.model {
			t.Errorf("providerName(%s, %q, %q) = %q, %q, want %q, %q", c.agent, c.id, c.name, p, n, c.provider, c.model)
		}
	}
}
