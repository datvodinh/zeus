package logins

import (
	"context"
	"os"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func started(t *testing.T, cli string) (*Service, *broker) {
	t.Helper()
	bare(t)
	bins := map[string]string{}
	if cli != "" {
		self, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		bins["codex"] = self
		t.Setenv(fakeCodexEnv, cli)
	}
	l, b := connect(t)
	life, stop := context.WithCancel(context.Background())
	l.SetLife(life)
	d := New(t.TempDir(), bins, quiet(), l)
	t.Cleanup(func() {
		flights := d.Flights()
		stop()
		for _, f := range flights {
			waitClosed(t, "the sign-in to stop", f.Done())
		}
	})
	return d, b
}

func TestStartSaysTheCodeAndSaysItAgainWhenAskedAgain(t *testing.T) {
	d, b := started(t, "code")
	d.Start(t.Context(), "codex")
	d.Start(t.Context(), "codex")
	if n := len(d.Flights()); n != 1 {
		t.Fatalf("%d sign-ins in flight, want one for both", n)
	}
	got := b.logins()
	if len(got) < 2 {
		t.Fatalf("reports %v, want one for each time it was asked", got)
	}
	for _, r := range got {
		if r.Harness != "codex" || r.Code != "ABCD-1234" || r.Url != "https://example.com/device" || r.ExpiresMs == 0 || r.Done {
			t.Fatalf("report %v", r)
		}
	}
}

func TestStartWhereNoCodeCanCome(t *testing.T) {
	for _, c := range []struct {
		name, cli, harness string
		ok                 bool
		why                string
	}{
		{"it is signed in already", "in", "codex", true, ""},
		{"the CLI refuses", "refuses", "codex", false, "device codes are switched off"},
		{"the CLI is not installed", "", "codex", false, "can be started from here"},
		{"an agent without such a sign-in", "code", "claude-code", false, "can be started from here"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, b := started(t, c.cli)
			d.Start(t.Context(), c.harness)
			var end *pb.LoginReport
			eventually(t, "the end of it", func() bool {
				for _, r := range b.logins() {
					if r.Done {
						end = r
					}
				}
				return end != nil
			})
			if end.Harness != c.harness || end.Ok != c.ok || !strings.Contains(end.Error, c.why) || (c.ok && end.Error != "") {
				t.Fatalf("report %v, want ok %v and why %q", end, c.ok, c.why)
			}
		})
	}
}

func TestARowSaysWhereASignInCanBeStarted(t *testing.T) {
	home := bare(t)
	bin := home + "/codex"
	write(t, bin, "")
	d, _ := service(t, map[string]string{"codex": bin, "opencode": bin, "grok-build": bin, "claude-code": bin})
	want := map[string]bool{"codex": true, "opencode": true, "grok-build": true, "claude-code": false, "gemini-cli": false}
	for harness, starts := range want {
		if got := d.found(t.Context(), harness).Starts; got != starts {
			t.Errorf("%s: starts %v, want %v", harness, got, starts)
		}
	}
	write(t, d.ChatGPTUnavailable(), "no device flow")
	if d.found(t.Context(), "opencode").Starts {
		t.Error("OpenCode whose ChatGPT sign-in does not work here can be started")
	}
}
