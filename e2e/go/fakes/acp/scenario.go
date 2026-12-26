package main

import (
	"fmt"
	"maps"
	"regexp"
)

// Scenario is a list of rules; the first rule whose match strings all occur in the prompt's event runs.
type Scenario struct {
	Rules []Rule `json:"rules"`
}

// Rule is one scripted turn.
type Rule struct {
	Match []string `json:"match"`
	Once  bool     `json:"once"`
	Model string   `json:"model"`
	Steps []Step   `json:"steps"`
}

// Step is one model action.
type Step struct {
	Text    string              `json:"text,omitempty"`
	Think   string              `json:"think,omitempty"`
	Cmd     string              `json:"cmd,omitempty"`
	Write   map[string]string   `json:"write,omitempty"`
	MCP     string              `json:"mcp,omitempty"`
	Args    map[string]any      `json:"args,omitempty"`
	Todo    []map[string]string `json:"todo,omitempty"`
	SleepMs int                 `json:"sleep_ms,omitempty"`
	Fail    string              `json:"fail,omitempty"`
	Exit    bool                `json:"exit,omitempty"`
	Limit   bool                `json:"limit,omitempty"`
}

var keyVars = map[string]string{
	"ANTHROPIC_API_KEY": "anthropic", "OPENAI_API_KEY": "openai", "OPENROUTER_API_KEY": "openrouter",
	"GOOGLE_GENERATIVE_AI_API_KEY": "google", "XAI_API_KEY": "xai", "OPENCODE_API_KEY": "opencode", "CLAUDE_CODE_OAUTH_TOKEN": "claude",
	"GEMINI_API_KEY": "google", "GOOGLE_API_KEY": "google",
}

func merge(a, b map[string]any) map[string]any {
	maps.Copy(a, b)
	return a
}

var tmpl = regexp.MustCompile(`\{\{(env|last|var)\.([a-zA-Z0-9_]+)\}\}`)

func (f *fake) expand(s string) string {
	return tmpl.ReplaceAllStringFunc(s, func(m string) string {
		p := tmpl.FindStringSubmatch(m)
		src := f.env
		switch p[1] {
		case "last":
			src = f.last
		case "var":
			src = f.vars
		}
		if v, ok := src[p[2]]; ok {
			return fmt.Sprint(v)
		}
		return ""
	})
}

func (f *fake) expandMap(m map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		if s, ok := v.(string); ok {
			out[k] = f.expand(s)
		} else {
			out[k] = v
		}
	}
	return out
}
