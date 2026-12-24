package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
)

// Scenario is a list of rules; the first rule whose match strings all occur in the turn's prompt runs.
type Scenario struct {
	Rules []Rule `json:"rules"`
}

// Rule is one scripted turn.
type Rule struct {
	Match []string `json:"match"`
	// Once rules run at most once per session.
	Once bool `json:"once"`
	// Model, when set, must equal the session's current model.
	Model string `json:"model"`
	// Capture keeps the first group of each pattern found in the prompt as {{var.name}}, such as the id of the
	// comment a thread was woken to answer.
	Capture map[string]string `json:"capture"`
	Steps   []Step            `json:"steps"`
}

// Step is one model action.
type Step struct {
	Text    string              `json:"text,omitempty"`
	Think   string              `json:"think,omitempty"`
	Tool    string              `json:"tool,omitempty"`
	Input   map[string]any      `json:"input,omitempty"`
	MCP     string              `json:"mcp,omitempty"`
	Args    map[string]any      `json:"args,omitempty"`
	Todo    []map[string]string `json:"todo,omitempty"`
	SleepMs int                 `json:"sleep_ms,omitempty"`
	// ChunkMs paces a text or think step: a pause after every three words, as a model streams.
	ChunkMs int    `json:"chunk_ms,omitempty"`
	Limit   bool   `json:"limit,omitempty"`
	Fail    string `json:"fail,omitempty"`
	// Error ends the turn with this error, as when the model's service refuses. Fail ends the process too.
	Error string `json:"error,omitempty"`
	// Usage sends a rate_limit_event with this utilization.
	Usage float64 `json:"usage,omitempty"`
	// Exit ends the turn and then the process (a crash or timeout between turns).
	Exit bool `json:"exit,omitempty"`
	// Reads takes the messages that came in the middle of the turn, as the CLI does between two steps.
	Reads bool `json:"reads,omitempty"`
	// Empty ends the turn without a word: the model gave nothing.
	Empty bool `json:"empty,omitempty"`
}

// follow reads the scenario, also between two turns: a test may change it while the program lives.
func (f *fake) follow() error {
	b, err := os.ReadFile(os.Getenv("FAKE_SCENARIO"))
	if err != nil {
		return fmt.Errorf("no scenario: %w", err)
	}
	if bytes.Equal(b, f.read) {
		return nil
	}
	var to Scenario
	if err := json.Unmarshal(b, &to); err != nil {
		return fmt.Errorf("bad scenario: %w", err)
	}
	f.scen, f.read, f.used = to, b, map[int]bool{}
	return nil
}

var tmpl = regexp.MustCompile(`\{\{(env|last|var)\.([a-zA-Z0-9_]+)\}\}`)

func (f *fake) capture(r *Rule, prompt string) {
	if f.vars == nil {
		f.vars = map[string]any{}
	}
	for name, pattern := range r.Capture {
		re, err := regexp.Compile(pattern)
		if err != nil {
			continue
		}
		if m := re.FindStringSubmatch(prompt); len(m) > 1 {
			f.vars[name] = m[1]
		}
	}
}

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
