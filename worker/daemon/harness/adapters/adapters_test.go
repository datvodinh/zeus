package adapters

import (
	"sort"
	"strings"
	"testing"
)

func TestGetReturnsTheAdapterOfEveryListedHarness(t *testing.T) {
	t.Parallel()
	for _, name := range Names() {
		a, err := Get(name)
		if err != nil {
			t.Errorf("Get(%q): %v", name, err)
			continue
		}
		if a.Name() != name {
			t.Errorf("Get(%q) returned the adapter of %q", name, a.Name())
		}
		if a.Binary() == "" && name != "computer-use" {
			t.Errorf("%s: no binary to detect it by", name)
		}
	}
}

func TestNamesListsEveryHarnessSortedAndOnce(t *testing.T) {
	t.Parallel()
	got := Names()
	want := []string{"claude-code", "codex", "computer-use", "gemini-cli", "grok-build", "opencode", "script"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
	if !sort.StringsAreSorted(got) {
		t.Errorf("Names() is not sorted: %v", got)
	}
}

func TestGetRefusesAnUnknownHarness(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"", "nope", "Claude-Code", "script "} {
		a, err := Get(name)
		if err == nil {
			t.Errorf("Get(%q) = %v, want an error", name, a)
			continue
		}
		if !strings.Contains(err.Error(), "no harness adapter") {
			t.Errorf("Get(%q) error = %q", name, err)
		}
	}
}

func TestNamesReturnsACopyTheCallerMayChange(t *testing.T) {
	t.Parallel()
	a := Names()
	a[0] = "changed"
	if b := Names(); b[0] == "changed" {
		t.Error("changing the returned list changed the next one")
	}
}
