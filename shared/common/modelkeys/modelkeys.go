// Package modelkeys names the environment variables a model provider's key or token is read from. A key is set in
// the daemon's own environment by the computer's owner and stays there: the broker stores none, hands none on, and
// never gives an agent a secret under one of these names.
package modelkeys

import (
	"os"
	"slices"
)

// ByHarness are the variables each agent can run on, read from the daemon's environment.
var ByHarness = map[string][]string{
	"claude-code":  {"ANTHROPIC_API_KEY"},
	"computer-use": {"ANTHROPIC_API_KEY"},
	"codex":        {"OPENAI_API_KEY"},
	"gemini-cli":   {"GEMINI_API_KEY"},
	"grok-build":   {"XAI_API_KEY"},
	"opencode": {
		"ANTHROPIC_API_KEY", "OPENAI_API_KEY", "OPENROUTER_API_KEY", "GOOGLE_GENERATIVE_AI_API_KEY", "XAI_API_KEY",
		"GROQ_API_KEY", "DEEPSEEK_API_KEY", "MISTRAL_API_KEY", "OPENCODE_API_KEY",
	},
}

// ByProvider is the variable each provider's key is in, for an agent that takes any provider (OpenCode).
var ByProvider = map[string]string{
	"anthropic": "ANTHROPIC_API_KEY", "openai": "OPENAI_API_KEY", "openrouter": "OPENROUTER_API_KEY",
	"google": "GOOGLE_GENERATIVE_AI_API_KEY", "xai": "XAI_API_KEY", "groq": "GROQ_API_KEY", "deepseek": "DEEPSEEK_API_KEY",
	"mistral": "MISTRAL_API_KEY", "opencode": "OPENCODE_API_KEY",
}

// tokens are the sign-in variables that are not a provider key but sign an agent in all the same.
var tokens = []string{"CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_AUTH_TOKEN", "GOOGLE_API_KEY"}

// Is says whether a variable holds a model key or sign-in of any agent.
func Is(name string) bool {
	for _, vs := range ByHarness {
		if slices.Contains(vs, name) {
			return true
		}
	}
	return slices.Contains(tokens, name)
}

// Has says whether this process's environment holds a key the harness can run on.
func Has(harness string) bool {
	for _, v := range ByHarness[harness] {
		if os.Getenv(v) != "" {
			return true
		}
	}
	return false
}
