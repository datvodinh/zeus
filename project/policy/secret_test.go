package policy

import "testing"

// A connection's values reach a thread once a person allowed it there, in every mode: the first need asks, every
// later one in the thread is allowed.
func TestAConnectionAsksOncePerThreadInEveryMode(t *testing.T) {
	for _, mode := range []string{"auto", "ask_installs", "ask_every", ""} {
		rules := ForMode(mode, Network{})
		req := Request{Action: "secret", Detail: "deploy"}
		if got := Decide(rules, req).Effect; got != Ask {
			t.Errorf("%q: a first need is %v, want ask", mode, got)
		}
		req.ApprovedInThread = true
		if got := Decide(rules, req).Effect; got != Allow {
			t.Errorf("%q: a need allowed in the thread is %v, want allow", mode, got)
		}
		if Pattern(req) != "secret|deploy" {
			t.Errorf("pattern %q", Pattern(req))
		}
	}
}
