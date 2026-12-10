package policy

import (
	"testing"

	"pgregory.net/rapid"
)

// Bug: the short list asked only before a push to a branch named main or master, so an agent pushed to a
// repository whose default branch is trunk or develop without asking you.
// Property: in every mode, a push whose destination is the repository's default branch asks, whatever it is called.
func TestAPushToTheDefaultBranchAlwaysAsks(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.SampledFrom([]string{"", "auto", "ask_installs", "ask_every"}).Draw(t, "mode")
		branch := rapid.StringMatching(`[a-z][a-z0-9-]{0,15}`).Draw(t, "default branch")
		dest := rapid.SampledFrom([]string{
			branch, "refs/heads/" + branch, "HEAD:" + branch, "+feature:refs/heads/" + branch,
		}).Draw(t, "destination")
		flags := rapid.SampledFrom([]string{"", "-u ", "--set-upstream "}).Draw(t, "flags")
		req := Request{Action: "shell", Detail: "git push " + flags + "origin " + dest, DefaultBranches: []string{branch}}
		if got := Decide(ForMode(mode, Network{}), req).Effect; got != Ask {
			t.Fatalf("%q with default branch %q = %v, want ask (mode %q)", req.Detail, branch, got, mode)
		}
	})
}
