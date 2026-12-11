package policy

import (
	"testing"

	"pgregory.net/rapid"
)

// Bug (H8): policy had no rule for a computer action that sends, buys or deletes, so any allow rule let one through.
// Property: whatever allow rules are saved, by whoever, for whichever agent and pattern, and in every mode, a send,
// buy or delete on a screen asks.
func TestNoAllowRuleSkipsAComputerClass(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.SampledFrom([]string{"", "auto", "ask_installs", "ask_every", "ask_risky"}).Draw(t, "mode")
		rules := ForMode(mode, Network{Blocked: []string{"evil.example"}, ListedOnly: rapid.Bool().Draw(t, "listed only")})
		for range rapid.IntRange(0, 6).Draw(t, "saved rules") {
			rules = append(rules, Rule{
				Effect:     Allow,
				Action:     rapid.SliceOfN(rapid.SampledFrom([]string{"cu_action", "cu_action:send", "cu_action:buy", "cu_action:delete", "shell", ""}), 0, 3).Draw(t, "actions"),
				Cmd:        rapid.SampledFrom([]string{"", "*", "click*", "click Send"}).Draw(t, "cmd"),
				Harness:    rapid.SliceOfN(rapid.SampledFrom([]string{"claude-code", "codex", "computer-use"}), 0, 2).Draw(t, "harness"),
				InWorktree: rapid.Bool().Draw(t, "in worktree"),
				After:      rapid.SampledFrom([]string{"", "first_approval_per_thread"}).Draw(t, "after"),
				Project:    rapid.SampledFrom([]string{"", "p1"}).Draw(t, "project"),
			})
		}
		req := Request{
			Project: "p1", Action: rapid.SampledFrom(ComputerClasses).Draw(t, "action"),
			Detail:  rapid.SampledFrom([]string{"click Send", "press enter on Buy now", "click (3, 4)"}).Draw(t, "detail"),
			Harness: rapid.SampledFrom([]string{"claude-code", "codex", "computer-use", "opencode"}).Draw(t, "agent"),
			Cwd:     "/w/th", Worktree: "/w/th", ApprovedInThread: rapid.Bool().Draw(t, "approved in thread"),
		}
		if got := Decide(rules, req).Effect; got != Ask {
			t.Fatalf("%s %q by %s in mode %q = %v, want ask", req.Action, req.Detail, req.Harness, mode, got)
		}
	})
}
