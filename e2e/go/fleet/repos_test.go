package fleet

import (
	"slices"
	"testing"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// New Project lists every repository your computers have, with the computers that have each one; a computer that is
// off stays listed, and a computer you removed does not.
func TestRepositoriesNameTheirComputers(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")
	dir := func() string { return t.TempDir() }
	b.Pair(app, stack.MachineOpts{Name: "linux-1", Repos: map[string]string{"acme/billing-web": dir(), "acme/docs-site": dir()}})
	studio := b.Pair(app, stack.MachineOpts{Name: "studio", Repos: map[string]string{"acme/billing-web": dir()}})

	id := func(name string) string {
		for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			if m.Name == name {
				return m.Id
			}
		}
		t.Fatalf("no machine %s", name)
		return ""
	}
	one, two := id("linux-1"), id("studio")
	expect := func(when string, want map[string][]string) {
		t.Helper()
		got := app.Do(&pb.Request_RepoList{RepoList: &pb.RepoList{}}).GetRepos()
		var names []string
		for _, it := range got.Items {
			names = append(names, it.Repo)
			if !slices.Equal(slices.Sorted(slices.Values(it.Machines)), slices.Sorted(slices.Values(want[it.Repo]))) {
				t.Fatalf("%s: %s is on %v, want %v", when, it.Repo, it.Machines, want[it.Repo])
			}
		}
		if len(names) != len(want) || !slices.IsSorted(names) || !slices.Equal(names, got.Repos) {
			t.Fatalf("%s: items %v, names %v, want %v", when, names, got.Repos, want)
		}
	}
	both := map[string][]string{"acme/billing-web": {one, two}, "acme/docs-site": {one}}
	expect("both on", both)
	studio.Proc.Stop()
	expect("studio off", both)
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: one, Decision: "revoke"}})
	expect("linux-1 removed", map[string][]string{"acme/billing-web": {two}})
}
