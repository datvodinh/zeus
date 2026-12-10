package workspaces

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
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
		passkeys: 2, pairedName: "mac-studio", downloads: []string{"linux-amd64"}, signed: true, mail: "smtp.acme.com", githubApp: true,
	}
	out := r.render()
	if !strings.Contains(out, "✓ First run done: first project 19 min after the claim") || strings.Contains(out, "of 6") {
		t.Fatalf("done list:\n%s", out)
	}
	if !strings.Contains(out, "✓ Mail via smtp.acme.com") || !strings.Contains(out, "✓ GitHub App") {
		t.Fatalf("broker settings:\n%s", out)
	}
}

func TestFirstRunRenderUnsignedDownloads(t *testing.T) {
	out := (&firstRun{downloads: []string{"linux-amd64"}}).render()
	if !strings.Contains(out, "! Daemon downloads: linux-amd64, unsigned") || !strings.Contains(out, "never update themselves") {
		t.Fatalf("unsigned downloads:\n%s", out)
	}
	out = (&firstRun{downloads: []string{"linux-amd64"}, signed: true}).render()
	if !strings.Contains(out, "✓ Daemon downloads: linux-amd64") || strings.Contains(out, "unsigned") {
		t.Fatalf("signed downloads:\n%s", out)
	}
}

func TestSignedNeedsTheManifestSignature(t *testing.T) {
	dir := t.TempDir()
	if signed(dir) || signed("") {
		t.Fatal("no signature, not signed")
	}
	if err := os.WriteFile(filepath.Join(dir, "release.json.sig"), []byte("sig"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !signed(dir) {
		t.Fatal("release.json.sig makes the folder signed")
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
