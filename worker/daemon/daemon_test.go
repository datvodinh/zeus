package daemon

import (
	"runtime"
	"slices"
	"testing"
)

// paired is a daemon on a computer that paired with a broker of its own; nothing is connected.
func paired(t *testing.T, cfg Config) *Daemon {
	t.Helper()
	d, err := New(pairedState(t, newAuthority(t)), cfg, quiet)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestADaemonIsNotMadeForAComputerThatIsNotPaired(t *testing.T) {
	t.Parallel()
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if d, err := New(st, Config{}, quiet); err == nil || d != nil {
		t.Fatal("a daemon was made with no pairing")
	}
}

func TestWhatAComputerSaysOfItselfFollowsItsConfig(t *testing.T) {
	t.Parallel()
	m := Facts(Config{
		Apps:        []string{"Numbers"},
		Repos:       map[string]string{"web": "/src/web", "api": "/src/api", "docs": "/src/docs"},
		HarnessBins: map[string]string{"codex": "/opt/no-such/codex"},
		Commands:    []Command{{Name: "uptime", Run: []string{"uptime"}}},
	})
	if !slices.Equal(m.Repos, []string{"api", "docs", "web"}) {
		t.Fatalf("repos %v, want them sorted", m.Repos)
	}
	if len(m.Commands) != 1 || m.Commands[0].Name != "uptime" || m.Commands[0].Returns == "" {
		t.Fatalf("commands %v", m.Commands)
	}
	if !slices.Contains(m.Harnesses, "codex") {
		t.Fatalf("a harness given its executable is not offered: %v", m.Harnesses)
	}
	if slices.Contains(m.Harnesses, "computer-use") || m.Screen.Sandbox || m.Screen.Host || m.Editor {
		t.Fatalf("a computer with no sidecar offers a screen: %v %v", m.Harnesses, m.Screen)
	}
	if m.Os == "darwin" || m.Os == "" || m.Arch != runtime.GOARCH || m.Apps[0] != "Numbers" {
		t.Fatalf("os %q, arch %q, apps %v", m.Os, m.Arch, m.Apps)
	}
	with := Facts(Config{SidecarCmd: []string{"sidecar"}, HostScreenCmd: []string{"sidecar", "--host"}})
	if !slices.Contains(with.Harnesses, "computer-use") || !with.Screen.Sandbox || !with.Screen.Host {
		t.Fatalf("a computer with a sidecar: %v %v", with.Harnesses, with.Screen)
	}
	if !slices.IsSorted(with.Harnesses) {
		t.Fatalf("harnesses %v, want them sorted", with.Harnesses)
	}
}
