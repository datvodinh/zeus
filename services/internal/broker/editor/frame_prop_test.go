package editor

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Bug: VS Code in the web app was a refused frame: the server's own `frame-ancestors 'self'` policy stayed beside the
// broker's, and a browser applies every policy it is sent. The fix takes the server's frame rules out.
// Property: whatever policies the editor server sends, the answer has exactly one frame rule, the broker's, and
// every other directive of the server's is still there, in order.
func TestOnlyTheAppMayFrameTheEditor(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		app := "http://app.example"
		names := []string{"default-src", "script-src", "frame-src", "frame-ancestors", "Frame-Ancestors", "img-src"}
		values := []string{"'self'", "'none'", "https://other.example", "*"}
		var policies, want []string
		for range rapid.IntRange(0, 4).Draw(t, "policies") {
			var ds []string
			for range rapid.IntRange(0, 5).Draw(t, "directives") {
				d := rapid.SampledFrom(names).Draw(t, "name") + " " + rapid.SampledFrom(values).Draw(t, "value")
				if !strings.EqualFold(strings.Fields(d)[0], "frame-ancestors") {
					want = append(want, d)
				}
				ds = append(ds, d)
			}
			policies = append(policies, strings.Join(ds, rapid.SampledFrom([]string{";", "; ", " ;  "}).Draw(t, "sep")))
		}
		got := framedBy(policies, app)
		var rest []string
		frames := 0
		for _, p := range got {
			for d := range strings.SplitSeq(p, ";") {
				d = strings.TrimSpace(d)
				if strings.EqualFold(strings.Fields(d)[0], "frame-ancestors") {
					frames++
					if d != "frame-ancestors "+app {
						t.Fatalf("frame rule %q in %q", d, got)
					}
					continue
				}
				rest = append(rest, d)
			}
		}
		if frames != 1 || strings.Join(rest, "|") != strings.Join(want, "|") {
			t.Fatalf("policies %q became %q", policies, got)
		}
	})
}
