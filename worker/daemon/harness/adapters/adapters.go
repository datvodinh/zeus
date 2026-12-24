// Package adapters is the list of harness adapters this daemon has. Adding a harness is one line here.
package adapters

import (
	"fmt"
	"sort"

	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/adapters/acp"
	"example.com/app/worker/daemon/harness/adapters/acp/quirks"
	"example.com/app/worker/daemon/harness/adapters/claudecode"
	"example.com/app/worker/daemon/harness/adapters/codex"
	"example.com/app/worker/daemon/harness/adapters/computeruse"
	"example.com/app/worker/daemon/harness/adapters/script"
)

var all = func() map[string]harness.Adapter {
	list := []harness.Adapter{claudecode.Adapter{}, codex.Adapter{}, computeruse.Adapter{}, script.Adapter{}}
	for _, a := range quirks.All {
		list = append(list, acp.New(a))
	}
	m := map[string]harness.Adapter{}
	for _, a := range list {
		m[a.Name()] = a
	}
	return m
}()

// Get is the adapter of the named harness.
func Get(name string) (harness.Adapter, error) {
	a, ok := all[name]
	if !ok {
		return nil, fmt.Errorf("no harness adapter %q", name)
	}
	return a, nil
}

// Reads says that a harness reads what it is sent in the middle of a turn: its process is a harness.Reader.
func Reads(name string) bool { return name == (claudecode.Adapter{}).Name() }

// Names lists the harnesses, sorted.
func Names() []string {
	out := make([]string, 0, len(all))
	for n := range all {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
