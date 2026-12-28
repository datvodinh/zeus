package auth

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"example.com/app/e2e/stack"
)

// brokerCmd runs one of the broker's operator commands against the test broker's database and data folder.
func brokerCmd(t *testing.T, b *stack.Broker, extra []string, args ...string) (string, error) {
	t.Helper()
	all := append([]string{"-data", b.DataDir, "-db", b.DB, "-public-url", b.URL}, extra...)
	out, err := exec.Command(stack.Bin(t, "broker"), append(all, args...)...).CombinedOutput()
	return string(out), err
}

// The setup link is printed again on demand while nobody owns the workspace, never made anew, and refused once
// someone does. This broker's database is empty, as a new one's is; the other tests' has been set up (stack.StartBroker).
func TestSetupLinkOnlyWhileUnclaimed(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{DB: stack.FreshDB(t)})
	token := b.SetupToken()
	out, err := brokerCmd(t, b, nil, "setup-link")
	if err != nil || !strings.Contains(out, b.URL+"/#setup="+token) {
		t.Fatalf("setup-link while unclaimed: %v\n%s", err, out)
	}
	if b.SetupToken() != token {
		t.Fatal("setup-link changed the setup token")
	}
	if st, _ := b.NewBrowser().Register("Dana", token); st != 200 {
		t.Fatalf("claim: %d", st)
	}
	out, err = brokerCmd(t, b, nil, "setup-link")
	if err == nil || strings.Contains(out, token) || !strings.Contains(out, "already has an owner") {
		t.Fatalf("setup-link once claimed: %v\n%s", err, out)
	}
}

// With no token file, setup-link says to start the broker rather than writing a token of its own.
func TestSetupLinkMakesNoToken(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	b.Stop()
	// With OpenBao the token is sealed by it.
	path := filepath.Join(b.DataDir, "owner-setup-token")
	if err := os.Remove(path + ".sealed"); err != nil {
		t.Fatal(err)
	}
	out, err := brokerCmd(t, b, nil, "setup-link")
	if err == nil {
		t.Fatalf("setup-link with no token file succeeded:\n%s", out)
	}
	for _, f := range []string{path, path + ".sealed"} {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Fatal("setup-link wrote a setup token")
		}
	}
}

// The first-run list: what is done, what is next, and the broker's own warnings for mail, downloads and the GitHub App.
func TestFirstRunReport(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	downloads := t.TempDir()
	dl := []string{"-downloads", downloads}

	out, err := brokerCmd(t, b, dl, "firstrun")
	if err != nil {
		t.Fatalf("firstrun: %v\n%s", err, out)
	}
	for _, want := range []string{
		"1 of 6", "✓ Stack up", "→ Set up your server", b.URL + "/#setup=" + b.SetupToken(),
		"· Add a passkey", "· Pair a machine", "· Add the GitHub App", "· Create a project",
		"No daemon downloads", "Mail: not set, so email sign-in is off",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("fresh broker: %q missing from\n%s", want, out)
		}
	}

	if err := os.WriteFile(filepath.Join(downloads, "daemon-linux-amd64"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	owner := b.NewBrowser()
	if st, _ := owner.Register("Dana", b.SetupToken()); st != 200 {
		t.Fatalf("claim: %d", st)
	}
	out, err = brokerCmd(t, b, dl, "firstrun")
	if err != nil {
		t.Fatalf("firstrun after the claim: %v\n%s", err, out)
	}
	for _, want := range []string{"3 of 6", "✓ Claimed", "✓ Passkey", "→ Pair a machine", "Daemon downloads: linux-amd64"} {
		if !strings.Contains(out, want) {
			t.Fatalf("claimed broker: %q missing from\n%s", want, out)
		}
	}
	if strings.Contains(out, "#setup=") {
		t.Fatalf("firstrun printed the setup link once claimed:\n%s", out)
	}
}

// A command the broker does not know, as a flag or a word, fails at once instead of starting a second broker.
func TestUnknownCommandStartsNoBroker(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	for _, args := range [][]string{{"firstrn"}, {"-cmd", "firstrn"}} {
		out, err := brokerCmd(t, b, nil, args...)
		if err == nil || !strings.Contains(out, "unknown command") || strings.Contains(out, "listening") {
			t.Fatalf("broker %v: %v\n%s", args, err, out)
		}
	}
	if out, err := brokerCmd(t, b, nil, "-cmd", "setup-link"); err != nil || !strings.Contains(out, "#setup=") {
		t.Fatalf("-cmd setup-link: %v\n%s", err, out)
	}
}

// An owner who claimed with an email code has no passkey yet, and the list says so.
func TestFirstRunReportNoPasskey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br := b.NewBrowser()
	if st, body := br.Post("/v1/auth/email/start", map[string]string{"email": "dana@example.com", "setupToken": b.SetupToken()}); st != 200 {
		t.Fatalf("email start: %d %s", st, body)
	}
	code := b.MailCode("dana@example.com")
	if st, body := br.Post("/v1/auth/email/finish", map[string]string{"email": "dana@example.com", "code": code}); st != 200 {
		t.Fatalf("email finish: %d %s", st, body)
	}
	out, err := brokerCmd(t, b, nil, "firstrun")
	if err != nil {
		t.Fatalf("firstrun: %v\n%s", err, out)
	}
	if !strings.Contains(out, "✓ Claimed") || !strings.Contains(out, "→ Add a passkey") {
		t.Fatalf("email-claimed broker:\n%s", out)
	}
}
