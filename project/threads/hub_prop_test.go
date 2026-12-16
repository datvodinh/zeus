package threads

import (
	"strings"
	"testing"

	"pgregory.net/rapid"

	"example.com/app/shared/db/gen/store"
)

// single-writer 2.5: a repository belongs to one project. Property: a thread may name its project's repository in any
// spelling, and no other repository, while the project has one.
func TestAThreadNamesOnlyItsProjectsRepository(t *testing.T) {
	part := rapid.StringMatching(`[a-z0-9][a-z0-9-]{0,8}`)
	rapid.Check(t, func(t *rapid.T) {
		owner, name := part.Draw(t, "owner"), part.Draw(t, "name")
		pr := store.Project{Name: "P", Repository: owner + "/" + name, Repos: []string{owner + "/" + name}}
		spelled := rapid.SampledFrom([]func(string) string{
			func(r string) string { return r }, strings.ToUpper, func(r string) string { return r + ".git" },
			func(r string) string { return "/" + r + "/" }, func(r string) string { return " " + r },
		}).Draw(t, "spelling")(owner + "/" + name)
		if !ownRepo(pr, spelled) || !ownRepo(pr, "") {
			t.Fatalf("%q is refused for %v", spelled, pr.Repository)
		}
		other := part.Draw(t, "other owner") + "/" + part.Draw(t, "other name")
		if ownRepo(pr, other) != strings.EqualFold(other, pr.Repository) {
			t.Fatalf("%q for a project of %q", other, pr.Repository)
		}
		if !ownRepo(store.Project{Name: "Old"}, other) {
			t.Fatalf("a project with no repository refused %q", other)
		}
	})
}
