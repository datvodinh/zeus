package daemon

import (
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
