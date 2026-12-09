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
		{"sandbox:mac_1", "r1", "sandbox:mac_1"}, {"host:mac_1", "", "host:mac_1"}, {"", "r1", "run:r1"}, {"", "", "run:"},
	} {
		if got := Key(c.desktop, c.run); got != c.want {
			t.Errorf("Key(%q, %q) = %q, want %q", c.desktop, c.run, got, c.want)
		}
	}
}

func TestGetMakesEachDesktopOnceByItsKind(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	run := w.set.Get("run:r1", "r1")
	if w.set.Get("run:r1", "another") != run || w.set.Find("run:r1") != run {
		t.Fatal("the same id gave two desktops")
	}
	if w.set.Find("run:r2") != nil {
		t.Fatal("Find made a desktop")
	}
	standing, host := w.set.Get("sandbox:mac_1", ""), w.set.Get("host:mac_1", "")
	cases := []struct {
		k        *Desktop
		kind     string
		standing bool
		cover    bool
		tail     string
	}{
		{run, "sandbox", false, true, w.log},
		{standing, "sandbox", true, false, "--name standing-desktop"},
		{host, "host", true, false, "host --display :0"},
	}
	for _, c := range cases {
		if c.k.kind != c.kind || c.k.standing != c.standing || c.k.cover != c.cover || !strings.HasSuffix(strings.Join(c.k.cmd, " "), c.tail) {
			t.Errorf("%s: kind %s, standing %v, cover %v, command %v", c.k.id, c.k.kind, c.k.standing, c.k.cover, c.k.cmd)
		}
	}
	if slices.Contains(w.set.sidecarCmd, "--name") {
		t.Error("the standing desktop's name was added to every sandbox's command")
	}
}

func TestClientBootsTheDesktopAndReportsItToTheBroker(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	k := w.set.Get("run:r1", "r1")
	sc, err := k.Client(deadline(t))
	if err != nil || sc == nil || sc.W != 1280 || sc.H != 800 {
		t.Fatalf("Client = %v, %v", sc, err)
	}
	again, err := k.Client(deadline(t))
	if err != nil || again != sc {
		t.Fatalf("a second Client booted another sidecar: %v", err)
	}
	eventually(t, "the booting and ready reports", func() bool {
		return slices.Equal(w.reports("run:r1"), []string{"booting/r1", "ready/r1"})
	})
	w.mu.Lock()
	last := w.reqs[len(w.reqs)-1].GetDesktopReport().GetDesktop()
	for _, r := range w.reqs {
		if dk := r.GetDesktopReport().GetDesktop(); dk != nil && dk.GetState() == "ready" {
			last = dk
		}
	}
	w.mu.Unlock()
	if last.GetWidth() != 1280 || last.GetHeight() != 800 || last.GetKind() != "sandbox" || last.GetStanding() {
		t.Errorf("the ready report = %v", last)
	}
	if n := strings.Count(strings.Join(w.calls(), "\n"), "start "); n != 1 {
		t.Errorf("the sidecar was started %d times", n)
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
		k := w.set.Get("sandbox:mac_1", "")
		sc, err := k.Client(deadline(t))
		if sc != nil || err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: Client = %v, %v", mode, sc, err)
		}
		eventually(t, "the off report", func() bool { return slices.Equal(w.reports("sandbox:mac_1"), []string{"booting", "off"}) })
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

func TestCloseStopsTheSidecarAndTheNextClientBootsItAgain(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	k := w.set.Get("sandbox:mac_1", "")
	if _, err := k.Client(deadline(t)); err != nil {
		t.Fatal(err)
	}
	k.Input(act("take_over"))
	k.Close()
	k.Close()
	if k.IsDriving() {
		t.Error("a closed desktop is still being driven")
	}
	eventually(t, "the sidecar's stop", func() bool { return slices.Contains(w.calls(), "stop null") })
	eventually(t, "the off report", func() bool {
		return slices.Equal(w.reports("sandbox:mac_1"), []string{"booting", "ready", "off"})
	})
	if _, err := k.Client(deadline(t)); err != nil {
		t.Fatalf("a closed desktop did not boot again: %v", err)
	}
	eventually(t, "a second boot", func() bool { return len(w.reports("sandbox:mac_1")) == 5 })
}

func TestDropClosesARunsDesktopAndForgetsIt(t *testing.T) {
	t.Parallel()
	w := newWorld(t, "ok")
	k := w.set.Get("run:r1", "r1")
	if _, err := k.Client(deadline(t)); err != nil {
		t.Fatal(err)
	}
	w.set.Drop(k)
	if w.set.Find("run:r1") != nil {
		t.Fatal("a dropped desktop is still in the set")
	}
	eventually(t, "the off report of a dropped desktop", func() bool {
		r := w.reports("run:r1")
		return len(r) > 0 && r[len(r)-1] == "off/r1"
	})
	if fresh := w.set.Get("run:r1", "r1"); fresh == k {
		t.Fatal("Get after Drop returned the closed desktop")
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
