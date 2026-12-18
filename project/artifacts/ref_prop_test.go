package artifacts

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// Bug: the coordinator showed an artifact by its title, was refused with no hint of its name, and read the thread again.
// Property: a title names an artifact exactly when one artifact of the project carries it, whatever its case and
// the space around it, and a refusal names every artifact the project has, up to the cap.
func TestATitleNamesAnArtifactOnlyWhenOneCarriesIt(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		titles := []string{"Q4 plan", "Release board", "Invoice flow", "Launch checklist"}
		n := rapid.IntRange(0, 30).Draw(t, "n")
		var known []named
		count := map[string]int{}
		for i := range n {
			title := rapid.SampledFrom(titles).Draw(t, "title")
			count[title]++
			known = append(known, named{Name: "a-" + string(rune('a'+i)), Title: title})
		}
		want := rapid.SampledFrom(titles).Draw(t, "want")
		asked := rapid.SampledFrom([]string{want, strings.ToUpper(want), "  " + strings.ToLower(want) + " "}).Draw(t, "asked")
		name, ok := byTitle(known, asked)
		if ok != (count[want] == 1) {
			t.Fatalf("%q among %v: found %v, though %d carry it", asked, known, ok, count[want])
		}
		if ok {
			for _, k := range known {
				if k.Title == want && k.Name != name {
					t.Fatalf("%q named %s, not %s", asked, name, k.Name)
				}
			}
		}
		if _, ok := byTitle(known, "  "); ok {
			t.Fatal("an empty title named an artifact")
		}
		said := has(known)
		for i, k := range known {
			if (i < hasShown) != strings.Contains(said, k.Name+" (") {
				t.Fatalf("the refusal %q and %s, artifact %d", said, k.Name, i)
			}
		}
		if (n == 0) != (said == "it has none yet") || (n > hasShown) != strings.HasSuffix(said, ", and more") {
			t.Fatalf("%d artifacts, and the refusal says %q", n, said)
		}
	})
}
