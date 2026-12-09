package policy

import (
	"testing"

	"pgregory.net/rapid"
)

// Bug: "ask every step" put a card in the Inbox for every host a run reached outside the allowlist (PR 138).
// Property: whatever the mode, the network settings and the host, a connection is allowed or refused, never asked;
// and with no block list and no "only listed hosts" it is allowed.
func TestAConnectionNeverAsks(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.SampledFrom([]string{"", "auto", "ask_installs", "ask_every", "ask_risky"}).Draw(t, "mode")
		listed := rapid.Bool().Draw(t, "listed only")
		host := rapid.SampledFrom([]string{"downloads.claude.ai", "api.datadoghq.com", "github.com", "169.254.169.254", "evil.example"})
		blocked := rapid.SliceOfDistinct(host, rapid.ID[string]).Draw(t, "blocked")
		req := Request{
			Action:          "network",
			Host:            host.Draw(t, "host"),
			EgressAllowlist: rapid.SliceOfDistinct(host, rapid.ID[string]).Draw(t, "allowlist"),
			Harness:         rapid.SampledFrom([]string{"claude-code", "codex", "computer-use"}).Draw(t, "harness"),
		}
		req.Detail = req.Host
		res := Decide(ForMode(mode, Network{Blocked: blocked, ListedOnly: listed}), req)
		if res.Effect == Ask {
			t.Fatalf("asked to connect to %s (mode %q)", req.Host, mode)
		}
		if !listed && len(blocked) == 0 && req.Host != "169.254.169.254" && res.Effect != Allow {
			t.Fatalf("%s refused with nothing blocked", req.Host)
		}
	})
}
