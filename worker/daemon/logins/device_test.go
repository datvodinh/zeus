package logins

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func waitClosed(t *testing.T, what string, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(10 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

func TestBinPrefersTheConfiguredExecutable(t *testing.T) {
	home := bare(t)
	d, _ := service(t, map[string]string{"codex": "/opt/codex"})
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
