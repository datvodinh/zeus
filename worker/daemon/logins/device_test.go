package logins

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness"
)

func waitClosed(t *testing.T, what string, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(10 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

func TestForSharesOneSignInAndReportsItsCodeThenItsEnd(t *testing.T) {
	d, b, _ := service(t, nil)
	finish := make(chan struct{})
	var calls atomic.Int32
	expires := time.UnixMilli(1900000000000)
	s := Signer{Harness: "codex", Device: func(_ context.Context, onCode func(harness.Device)) error {
		calls.Add(1)
		onCode(harness.Device{Code: "ABCD-1234", URL: "https://example.com/device", Expires: expires})
		<-finish
		return nil
	}}
	f := d.For(s)
	if again := d.For(s); again != f {
		t.Fatal("a second run got its own sign-in while one is in flight")
	}
	waitClosed(t, "the code", f.Ready())
	if dv := f.Code(); dv.Code != "ABCD-1234" || dv.URL != "https://example.com/device" || !dv.Expires.Equal(expires) {
		t.Fatalf("code %+v", dv)
	}
	if got := d.Flights(); len(got) != 1 || got[0] != f {
		t.Fatalf("flights %v", got)
	}
	close(finish)
	waitClosed(t, "the end", f.Done())
	if f.Err() != nil {
		t.Fatalf("err %v", f.Err())
	}
	eventually(t, "both reports", func() bool { return len(b.logins()) == 2 })
	got := b.logins()
	if got[0].Harness != "codex" || got[0].Code != "ABCD-1234" || got[0].Url != "https://example.com/device" || got[0].ExpiresMs != expires.UnixMilli() || got[0].Done {
		t.Fatalf("code report %v", got[0])
	}
	if !got[1].Done || !got[1].Ok || got[1].Harness != "codex" {
		t.Fatalf("end report %v", got[1])
	}
	if len(d.Flights()) != 0 {
		t.Fatal("the ended sign-in is still in flight")
	}
	if calls.Load() != 1 {
		t.Fatalf("the device sign-in ran %d times", calls.Load())
	}
}

func TestForStartsAFreshSignInOnceTheLastOneEnded(t *testing.T) {
	d, _, _ := service(t, nil)
	s := Signer{Harness: "grok-build", Device: func(context.Context, func(harness.Device)) error { return nil }}
	first := d.For(s)
	waitClosed(t, "the first", first.Done())
	second := d.For(s)
	if second == first {
		t.Fatal("the ended sign-in was handed out again")
	}
	waitClosed(t, "the second", second.Done())
}

func TestForKeepsEachHarnessOwnSignIn(t *testing.T) {
	d, _, _ := service(t, nil)
	hold := make(chan struct{})
	dev := func(context.Context, func(harness.Device)) error { <-hold; return nil }
	a, b := d.For(Signer{Harness: "codex", Device: dev}), d.For(Signer{Harness: "opencode", Device: dev})
	if a == b || len(d.Flights()) != 2 {
		t.Fatalf("flights %d", len(d.Flights()))
	}
	close(hold)
	waitClosed(t, "codex", a.Done())
	waitClosed(t, "opencode", b.Done())
}

func TestASignInThatCannotStartEndsWithErrNoDeviceAndReportsFailure(t *testing.T) {
	d, b, _ := service(t, nil)
	var calls atomic.Int32
	f := d.For(Signer{Harness: "opencode", Device: func(context.Context, func(harness.Device)) error {
		calls.Add(1)
		return harness.ErrNoDevice
	}})
	// A run is waiting: only a code that expired is asked for again, never a sign-in that cannot start.
	f.Wait(1)
	waitClosed(t, "ready", f.Ready())
	waitClosed(t, "done", f.Done())
	if !errors.Is(f.Err(), harness.ErrNoDevice) {
		t.Fatalf("err %v", f.Err())
	}
	if f.Code().Code != "" {
		t.Fatalf("a code %q with no device", f.Code().Code)
	}
	eventually(t, "the end report", func() bool { return len(b.logins()) == 1 })
	if r := b.logins()[0]; !r.Done || r.Ok {
		t.Fatalf("report %v", r)
	}
	if calls.Load() != 1 {
		t.Fatalf("asked %d times", calls.Load())
	}
}

func TestAFailedSignInNobodyWaitsOnIsNotAskedAgain(t *testing.T) {
	d, b, _ := service(t, nil)
	var calls atomic.Int32
	f := d.For(Signer{Harness: "codex", Device: func(context.Context, func(harness.Device)) error {
		calls.Add(1)
		return errors.New("the sign-in code expired")
	}})
	waitClosed(t, "done", f.Done())
	if f.Err() == nil || f.Err().Error() != "the sign-in code expired" {
		t.Fatalf("err %v", f.Err())
	}
	eventually(t, "the end report", func() bool { return len(b.logins()) == 1 })
	if r := b.logins()[0]; !r.Done || r.Ok {
		t.Fatalf("report %v", r)
	}
	if calls.Load() != 1 {
		t.Fatalf("asked %d times", calls.Load())
	}
}

func TestASignInCutShortByTheDaemonStoppingReportsNothing(t *testing.T) {
	l, b := connect(t)
	d := New(t.TempDir(), nil, quiet(), l)
	life, stop := context.WithCancel(context.Background())
	l.SetLife(life)
	f := d.For(Signer{Harness: "codex", Device: func(ctx context.Context, _ func(harness.Device)) error {
		<-ctx.Done()
		return nil
	}})
	// A waiting run does not keep a stopped daemon asking.
	f.Wait(1)
	stop()
	waitClosed(t, "done", f.Done())
	if n := len(b.logins()); n != 0 {
		t.Fatalf("%d reports after the daemon stopped", n)
	}
}

func TestBinPrefersTheConfiguredExecutable(t *testing.T) {
	home := bare(t)
	d, _, _ := service(t, map[string]string{"codex": "/opt/codex"})
	if got := d.Bin("codex"); got != "/opt/codex" {
		t.Fatalf("Bin = %q", got)
	}
	if got := d.Bin("opencode"); got != "" {
		t.Fatalf("a CLI that is not installed: Bin = %q", got)
	}
	if got := d.Bin("no-such-harness"); got != "" {
		t.Fatalf("unknown harness: Bin = %q", got)
	}
	if got := d.Bin("computer-use"); got != "" {
		t.Fatalf("a harness with no CLI: Bin = %q", got)
	}
	// On PATH: found by the adapter's own binary name.
	bin := filepath.Join(home, "no-binaries", "grok")
	write(t, bin, "#!/bin/sh\n")
	if err := os.Chmod(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	if got := d.Bin("grok-build"); filepath.Base(got) != "grok" && os.PathSeparator == '/' {
		t.Fatalf("on PATH: Bin = %q", got)
	}
}

func TestCodexHomeIsTheDaemonsOwnOnceSignedInElseTheMachines(t *testing.T) {
	home := bare(t)
	d, _, dir := service(t, nil)
	own := filepath.Join(dir, "homes", "codex")
	if got := d.CodexHome(); got != own {
		t.Fatalf("nothing signed in: %q, want the daemon's own %q", got, own)
	}
	t.Setenv("CODEX_HOME", "")
	write(t, filepath.Join(home, ".codex", "auth.json"), "{}")
	if got := d.CodexHome(); got != filepath.Join(home, ".codex") {
		t.Fatalf("~/.codex signed in: %q", got)
	}
	machine := filepath.Join(home, "machine-codex")
	t.Setenv("CODEX_HOME", machine)
	if got := d.CodexHome(); got != own {
		t.Fatalf("$CODEX_HOME not signed in: %q, want the daemon's own", got)
	}
	write(t, filepath.Join(machine, "auth.json"), "")
	if got := d.CodexHome(); got != own {
		t.Fatalf("an empty auth.json is no sign-in: %q", got)
	}
	write(t, filepath.Join(machine, "auth.json"), "{}")
	if got := d.CodexHome(); got != machine {
		t.Fatalf("$CODEX_HOME signed in: %q", got)
	}
	write(t, filepath.Join(own, "auth.json"), "{}")
	if got := d.CodexHome(); got != own {
		t.Fatalf("the daemon's own sign-in wins: %q", got)
	}
}

func TestOfferCodex(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name          string
		cli           string // "", "in", "out", "missing"
		key           string
		marker        *string
		wantMarker    *string
		wantReportOk  bool
		wantFlight    bool
		wantNoReports bool
	}{
		{name: "no Codex on this machine: nothing", cli: "", wantNoReports: true},
		{name: "a key in the environment: nobody is asked", cli: "out", key: "sk", wantNoReports: true},
		{name: "signed in, never offered: marked done without a report", cli: "in", wantMarker: new("done"), wantNoReports: true},
		{name: "signed in after an offer: the Inbox item clears", cli: "in", marker: new(""), wantMarker: new("done"), wantReportOk: true},
		{name: "already done: the CLI is not asked", cli: "missing", marker: new("done"), wantMarker: new("done"), wantNoReports: true},
		{name: "a CLI that cannot be asked: nothing is written", cli: "missing", wantNoReports: true},
		{name: "signed out, first connection: offered once", cli: "out", wantMarker: new(""), wantFlight: true},
		{name: "signed out, offered before: not offered again", cli: "out", marker: new(""), wantMarker: new(""), wantNoReports: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			home := bare(t)
			t.Setenv("OPENAI_API_KEY", c.key)
			bins := map[string]string{}
			switch c.cli {
			case "in", "out":
				bins["codex"] = self
				t.Setenv(fakeCodexEnv, c.cli)
			case "missing":
				bins["codex"] = filepath.Join(home, "no-codex-here")
			}
			l, b := connect(t)
			life, stop := context.WithCancel(context.Background())
			defer stop()
			l.SetLife(life)
			dir := t.TempDir()
			d := New(dir, bins, quiet(), l)
			marker := filepath.Join(dir, "codex-login-offered")
			if c.marker != nil {
				write(t, marker, *c.marker)
			}
			d.OfferCodex()
			got, err := os.ReadFile(marker)
			switch {
			case c.wantMarker == nil && err == nil:
				t.Fatalf("marker written: %q", got)
			case c.wantMarker != nil && (err != nil || string(got) != *c.wantMarker):
				t.Fatalf("marker %q (%v), want %q", got, err, *c.wantMarker)
			}
			flights := d.Flights()
			if (len(flights) == 1) != c.wantFlight {
				t.Fatalf("%d sign-ins in flight, want one: %v", len(flights), c.wantFlight)
			}
			if c.wantReportOk {
				eventually(t, "the report", func() bool { return len(b.logins()) == 1 })
				if r := b.logins()[0]; !r.Done || !r.Ok || r.Harness != "codex" {
					t.Fatalf("report %v", r)
				}
			}
			if c.wantNoReports && len(b.logins()) != 0 {
				t.Fatalf("reports %v", b.logins())
			}
			// The offered sign-in ends with the daemon, and its CLI with it.
			stop()
			for _, f := range flights {
				waitClosed(t, "the offered sign-in to stop", f.Done())
			}
		})
	}
}
