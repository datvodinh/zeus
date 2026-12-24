package desktops

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestKeyIsTheDesktopNamedOrTheRunsOwn(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ desktop, run, want string }{
		{"host:mac_1", "r1", "host:mac_1"}, {"host:mac_1", "", "host:mac_1"}, {"", "r1", "run:r1"}, {"", "", "run:"},
	} {
		if got := Key(c.desktop, c.run); got != c.want {
			t.Errorf("Key(%q, %q) = %q, want %q", c.desktop, c.run, got, c.want)
		}
	}
}

func TestADesktopThisComputerCannotRunSaysWhy(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "none")
	for id, want := range map[string]string{
		"run:r1":     "this computer has no desktops (it needs Docker or Podman and the sandbox)",
		"host:mac_1": "this computer cannot show its real screen (start the daemon with -host-screen)",
	} {
		sc, err := w.set.Get(id, "").Client(deadline(t))
		if sc != nil || err == nil || err.Error() != want {
			t.Errorf("%s: Client = %v, %v", id, sc, err)
		}
	}
}

func TestASidecarThatDoesNotStartLeavesTheDesktopOff(t *testing.T) {
	t.Parallel()
	for mode, want := range map[string]string{"nostart": "sandbox did not start: no container runtime", "missing": "no-such-sidecar"} {
		w := newWorld(t, mode)
		k := w.set.Get("run:r1", "")
		sc, err := k.Client(deadline(t))
		if sc != nil || err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: Client = %v, %v", mode, sc, err)
		}
		eventually(t, "the off report", func() bool { return slices.Equal(w.reports("run:r1"), []string{"booting", "off"}) })
	}
}

func TestClientGivesUpWhenItsContextEndsBeforeTheDesktopIsReady(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "hang")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if sc, err := w.set.Get("run:r1", "r1").Client(ctx); sc != nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Client = %v, %v", sc, err)
	}
}

func TestADesktopClosedWhileItBootsIsNotHandedOut(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "hang")
	k := w.set.Get("run:r1", "r1")
	k.Boot()
	got := make(chan error, 1)
	go func() {
		_, err := k.Client(deadline(t))
		got <- err
	}()
	eventually(t, "the booting report", func() bool { return len(w.reports("run:r1")) == 1 })
	k.mu.Lock()
	ready := k.ready
	k.mu.Unlock()
	k.Close()
	w.endLife()
	select {
	case <-ready:
	case <-time.After(30 * time.Second):
		t.Fatal("the boot never ended after the desktop was closed")
	}
	k.mu.Lock()
	sc := k.sc
	k.mu.Unlock()
	if sc != nil {
		t.Fatal("a desktop closed while booting kept its sidecar")
	}
	if err := <-got; err == nil {
		t.Fatal("a desktop closed while booting handed out a client")
	}
}

// An update of this daemon waits for the desktops that would end with it.
func TestTheDesktopsOfRunsThatAreUpAreCounted(t *testing.T) {
	t.Parallel()
	for mode, up := range map[string]int{"none": 0, "hang": 1, "ok": 1} {
		w := newWorld(t, mode)
		k := w.set.Get("run:r1", "r1")
		if n := w.set.Count(); n != 0 {
			t.Errorf("%s: %d are up before one was asked for", mode, n)
		}
		k.Boot()
		w.set.Get("host:mac_1", "").Boot() // it has nothing to lose
		if n := w.set.Count(); n != up {
			t.Errorf("%s: %d are up", mode, n)
		}
		k.Close()
		if n := w.set.Count(); n != 0 {
			t.Errorf("%s: %d are up when it is closed", mode, n)
		}
	}
}

func TestTheRealScreenIsLentToOneRunAndTakenBack(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	k := w.set.Get("host:mac_1", "")
	if k.LentTo("r1") || !k.LentTo("") {
		t.Fatal("a new real screen is lent")
	}
	k.Lend("r1")
	if !k.LentTo("r1") || k.LentTo("r2") {
		t.Fatal("Lend did not lend the screen to r1 only")
	}
	k.Release("r2")
	if !k.LentTo("r1") {
		t.Fatal("another run's release took the screen from r1")
	}
	k.Release("r1")
	k.Release("r1")
	if k.LentTo("r1") {
		t.Fatal("the screen is still lent after its run released it")
	}
	k.Lend("r3")
	k.Input(act("release"))
	if k.LentTo("r3") {
		t.Fatal("the person's release did not take the screen back")
	}
	k.Lend("r4")
	k.Close()
	if k.LentTo("r4") {
		t.Fatal("closing the real screen left it lent")
	}
	eventually(t, "a report at each change of hands", func() bool {
		return slices.Equal(w.reports("host:mac_1"), []string{"off/r1", "off", "off/r3", "off", "off/r4", "off"})
	})
}
