package workspaces

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"example.com/app/broker/pkg/fleet"
)

func TestFirstRunRenderNextStep(t *testing.T) {
	start := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	r := firstRun{started: start, claimed: start.Add(2 * time.Minute), passkeys: 1, downloadDir: "/downloads"}
	out := r.render()
	for _, want := range []string{
		"3 of 6", "✓ Claimed", "2 min after start", "✓ Passkey", "1 registered", "→ Pair a computer",
		"· Add the GitHub App", "mise run configure --github-app", "· Create a project",
		"No daemon downloads", "Mail: not set, so email sign-in is off; people sign in with passkeys",
		"Turn it on: mise run configure --smtp",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("%q missing from\n%s", want, out)
		}
	}
	if strings.Count(out, "→") != 1 {
		t.Fatalf("one next step only:\n%s", out)
	}
}

func TestFirstRunRenderMailOutbox(t *testing.T) {
	out := (&firstRun{outbox: true}).render()
	if !strings.Contains(out, "mail-outbox.jsonl") || strings.Contains(out, "email sign-in is off") {
		t.Fatalf("outbox on:\n%s", out)
	}
}

func TestFirstRunRenderDone(t *testing.T) {
	start := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	r := firstRun{
		started: start, claimed: start.Add(time.Minute), paired: start.Add(7 * time.Minute), project: start.Add(20 * time.Minute),
		passkeys: 2, pairedName: "mac-studio", downloads: []string{"linux-amd64"}, release: fleet.DownloadsCheck{Signed: true, Served: true}, mail: "smtp.acme.com", githubApp: true,
	}
	out := r.render()
	if !strings.Contains(out, "✓ First run done: first project 19 min after the claim") || strings.Contains(out, "of 6") {
		t.Fatalf("done list:\n%s", out)
	}
	if !strings.Contains(out, "✓ Mail via smtp.acme.com") || !strings.Contains(out, "✓ GitHub App") {
		t.Fatalf("broker settings:\n%s", out)
	}
}

// Doctor says what the pairing screen will do with the downloads: a signed release, unsigned builds served because
// the operator allowed them, or builds pairing refuses (D4 of security-hardening).
func TestFirstRunRenderUnsignedDownloads(t *testing.T) {
	out := (&firstRun{downloads: []string{"linux-amd64"}, release: fleet.DownloadsCheck{Served: true}}).render()
	if !strings.Contains(out, "! Daemon downloads: linux-amd64, unsigned") || !strings.Contains(out, "never update themselves") ||
		!strings.Contains(out, "checked against this broker only") {
		t.Fatalf("unsigned downloads served:\n%s", out)
	}
	out = (&firstRun{downloads: []string{"linux-amd64"}, release: fleet.DownloadsCheck{Why: "release.json is not signed by the release key"}}).render()
	for _, want := range []string{"! Daemon downloads: linux-amd64, not served: release.json is not signed by the release key", "pairing refuses", "-unsigned-downloads"} {
		if !strings.Contains(out, want) {
			t.Fatalf("downloads pairing refuses lack %q:\n%s", want, out)
		}
	}
	out = (&firstRun{downloads: []string{"linux-amd64"}, release: fleet.DownloadsCheck{Signed: true, Served: true}}).render()
	if !strings.Contains(out, "✓ Daemon downloads: linux-amd64") || strings.Contains(out, "unsigned") {
		t.Fatalf("signed downloads:\n%s", out)
	}
}

func TestDownloadsNamesOnlyDaemonBuilds(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"daemon-darwin-arm64", "daemon-windows-amd64.exe", "checksums.txt", "daemon-release.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := downloads(dir), []string{"darwin-arm64", "windows-amd64"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("downloads %v, want %v", got, want)
	}
	if downloads("") != nil || downloads(filepath.Join(dir, "missing")) != nil {
		t.Fatal("no folder names nothing")
	}
}

func TestMailHost(t *testing.T) {
	for in, want := range map[string]string{"": "", "smtp://u:p@smtp.acme.com:587": "smtp.acme.com", "nonsense": "set"} {
		if got := mailHost(in); got != want {
			t.Fatalf("mailHost(%q) = %q, want %q", in, got, want)
		}
	}
}
