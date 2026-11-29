package main

import (
	"fmt"
	"regexp"
)

// Scenario is a list of rules; the first rule whose match strings all occur in the turn's input runs.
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
	Usage   float64             `json:"usage,omitempty"`
	Limit   bool                `json:"limit,omitempty"`
	Fail    string              `json:"fail,omitempty"`
	Exit    bool                `json:"exit,omitempty"`
	// Refresh asks the client for fresh ChatGPT tokens (account/chatgptAuthTokens/refresh), as Codex does when the
	// backend refuses the access token.
	Refresh bool `json:"refresh,omitempty"`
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
		out[k] = f.expandAny(v)
	}
	return out
}

func (f *fake) expandAny(v any) any {
	switch x := v.(type) {
	case string:
		return f.expand(x)
	case map[string]any:
		return f.expandMap(x)
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = f.expandAny(e)
		}
		return out
	}
	return v
}
