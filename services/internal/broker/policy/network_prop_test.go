package policy

import (
	"testing"

	"pgregory.net/rapid"
)

// Bug: an environment set to "ask every step" put a card in the Inbox for every host a run reached outside the
// allowlist ("network access to downloads.claude.ai"), and the coordinator relayed each one into the chat (PR 138).
// Property: whatever the modes, the network settings and the host, a connection is allowed or refused, never asked;
// and with no block list and no "only listed hosts" it is allowed.
func TestAConnectionNeverAsks(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.SampledFrom([]string{"", "auto", "ask_installs", "ask_every", "ask_risky"})
		envs := []string{"dev", "staging", "prod"}
		modes := map[string]string{}
		listed := map[string]bool{}
		for _, e := range envs {
			modes[e] = mode.Draw(t, "mode "+e)
			listed[e] = rapid.Bool().Draw(t, "listed only "+e)
		}
		host := rapid.SampledFrom([]string{"downloads.claude.ai", "api.datadoghq.com", "github.com", "169.254.169.254", "evil.example"})
		blocked := rapid.SliceOfDistinct(host, rapid.ID[string]).Draw(t, "blocked")
		req := Request{
			Env:             rapid.SampledFrom(envs).Draw(t, "env"),
			Action:          "network",
			Host:            host.Draw(t, "host"),
			EgressAllowlist: rapid.SliceOfDistinct(host, rapid.ID[string]).Draw(t, "allowlist"),
			Harness:         rapid.SampledFrom([]string{"claude-code", "codex", "computer-use"}).Draw(t, "harness"),
		}
		req.Detail = req.Host
		res := Decide(ForModes(modes, Network{Blocked: blocked, ListedOnly: listed}), req)
		if res.Effect == Ask {
			t.Fatalf("asked to connect to %s in %s (mode %q)", req.Host, req.Env, modes[req.Env])
		}
		quiet := true
		for _, e := range envs {
			quiet = quiet && !listed[e]
		}
		if quiet && len(blocked) == 0 && req.Host != "169.254.169.254" && res.Effect != Allow {
			t.Fatalf("%s refused with nothing blocked", req.Host)
		}
	})
}
