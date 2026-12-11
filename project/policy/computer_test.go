package policy

import "testing"

// A computer action that sends, buys or deletes asks in every mode, over a saved Always and an agent's allowance;
// one that only looks or fills does not.
func TestComputerClassesAreOnTheShortList(t *testing.T) {
	t.Parallel()
	saved := []Rule{
		{Effect: Allow, Action: []string{"cu_action:send"}, Cmd: "*", ID: "r1"},
		{Effect: Allow, Action: []string{"cu_action"}},
		{Effect: Allow},
	}
	for _, mode := range []string{"", "auto", "ask_installs", "ask_every"} {
		for _, extra := range [][]Rule{nil, saved} {
			rules := append(ForMode(mode, Network{}), extra...)
			for _, action := range ComputerClasses {
				res := Decide(rules, Request{Action: action, Detail: "click Send", Harness: "codex"})
				if res.Effect != Ask || res.Rule == nil || !res.Rule.Firm || res.Risk != "high" {
					t.Errorf("%s in mode %q with %d saved rules = %v %v", action, mode, len(extra), res.Effect, res.Rule)
				}
			}
			if mode == "ask_every" {
				continue
			}
			if got := Decide(rules, Request{Action: "cu_action", Detail: "click"}).Effect; got != Allow {
				t.Errorf("a plain computer action in mode %q = %v, want allow", mode, got)
			}
		}
	}
}
