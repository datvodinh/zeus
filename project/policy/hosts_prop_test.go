package policy

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Bug: a block-list entry that was not a host (a URL, a path) was trimmed silently and then matched nothing.
// Property: an entry is taken only as what the policy matches (lowercase, no scheme, path, port or space), taking it
// again changes nothing, and a blocked entry that was taken blocks the host it names.
func TestABlockedEntryIsTakenOnlyAsAHost(t *testing.T) {
	label := rapid.StringMatching(`[a-zA-Z0-9]([a-zA-Z0-9-]{0,8}[a-zA-Z0-9])?`)
	rapid.Check(t, func(t *rapid.T) {
		labels := rapid.SliceOfN(label, 1, 4).Draw(t, "labels")
		name := strings.Join(labels, ".")
		entry := rapid.SampledFrom([]string{
			name, "*." + name, " " + name + " ", name + ":8080", "https://" + name, name + "/path", "ftp://" + name,
			"a b." + name, "[" + name + "]",
		}).Draw(t, "entry")
		host, ok := BlockedHost(entry)
		if strings.Contains(entry, "://") || strings.Contains(entry, "/") || strings.Contains(strings.TrimSpace(entry), " ") {
			if ok {
				t.Fatalf("%q taken as %q", entry, host)
			}
			return
		}
		if strings.HasPrefix(entry, "[") {
			return
		}
		if !ok {
			t.Fatalf("%q refused", entry)
		}
		if host != strings.ToLower(host) || strings.ContainsAny(host, " /:") {
			t.Fatalf("%q taken as %q", entry, host)
		}
		if again, ok := BlockedHost(host); !ok || again != host {
			t.Fatalf("%q taken again as %q, %v", host, again, ok)
		}
		reach := strings.ToLower(name)
		if strings.HasPrefix(host, "*.") {
			reach = "www." + reach
		}
		res := Decide(ForMode("", Network{Blocked: []string{host}}), Request{Action: "network", Host: reach, Detail: reach})
		if res.Effect != Deny {
			t.Fatalf("%q blocked as %q, and %s was %s", entry, host, reach, res.Effect)
		}
	})
}
