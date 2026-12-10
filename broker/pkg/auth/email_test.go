package auth

import (
	"bufio"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestValidEmail(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"ada@example.com":           true,
		"a.b+c@mail.example.org":    true,
		"a@b@example.com":           true,
		"":                          false,
		"ada":                       false,
		"@example.com":              false,
		"ada@":                      false,
		"ada@example":               false,
		"ada@b.c":                   true,
		"ada@b.":                    false,
		"ada lovelace@example.com":  false,
		"ada@exa mple.com":          false,
		"ada@example.com\r\nBcc: x": false,
		"ada\t@example.com":         false,
		"<ada@example.com>":         false,
		"ada.lovelace.example.com":  false,
		strings.Repeat("a", 10_000): false,
	}
	for in, want := range cases {
		if got := validEmail(in); got != want {
			t.Errorf("validEmail(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestNameFromEmail(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"ada@example.com":          "Ada",
		"ada.lovelace@example.com": "Ada",
		"grace_hopper@example.com": "Grace",
		"a-b@example.com":          "A",
		"dev+tag@example.com":      "Dev",
		".ada@example.com":         "Ada",
		"...@example.com":          "Owner",
		"@example.com":             "Owner",
		"":                         "Owner",
		"Ada@example.com":          "Ada",
	}
	for in, want := range cases {
		if got := nameFromEmail(in); got != want {
			t.Errorf("nameFromEmail(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSixDigitsIsAlwaysSixDigits(t *testing.T) {
	t.Parallel()
	shape := regexp.MustCompile(`^[0-9]{6}$`)
	seen := map[string]bool{}
	for range 500 {
		c := sixDigits()
		if !shape.MatchString(c) {
			t.Fatalf("sixDigits() = %q", c)
		}
		seen[c] = true
	}
	if len(seen) < 400 {
		t.Fatalf("500 codes held only %d different ones", len(seen))
	}
}

func TestMailUsesTheConfiguredSender(t *testing.T) {
	t.Parallel()
	var got []string
	outbox := filepath.Join(t.TempDir(), "outbox")
	a, _ := newDownAuth(t, func(c *Config) {
		c.MailOutbox = outbox
		c.Mail = func(to, subject, body string) error {
			got = []string{to, subject, body}
			return nil
		}
	})
	if err := a.mail("ada@example.com", "S", "B"); err != nil {
		t.Fatalf("mail: %v", err)
	}
	if strings.Join(got, "|") != "ada@example.com|S|B" {
		t.Fatalf("sender got %q", got)
	}
	if _, err := os.Stat(outbox); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the outbox was written although a sender is configured (stat: %v)", err)
	}
}

func TestMailReturnsTheSendersError(t *testing.T) {
	t.Parallel()
	boom := errors.New("relay refused")
	a, _ := newDownAuth(t, func(c *Config) { c.Mail = func(_, _, _ string) error { return boom } })
	if err := a.mail("ada@example.com", "S", "B"); !errors.Is(err, boom) {
		t.Fatalf("mail = %v, want %v", err, boom)
	}
}

func TestMailWithNothingConfiguredFails(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	if err := a.mail("ada@example.com", "S", "B"); err == nil || err.Error() != "no mail configured" {
		t.Fatalf("mail = %v, want no mail configured", err)
	}
}

func TestMailAppendsOneJSONLineAMessageToAnOwnerOnlyOutbox(t *testing.T) {
	t.Parallel()
	outbox := filepath.Join(t.TempDir(), "outbox.jsonl")
	a, _ := newDownAuth(t, func(c *Config) { c.MailOutbox = outbox })
	before := time.Now().UTC().Add(-time.Second)
	for _, to := range []string{"ada@example.com", "grace@example.com"} {
		if err := a.mail(to, "Your sign-in code", "line one\nline \"two\""); err != nil {
			t.Fatalf("mail: %v", err)
		}
	}
	info, err := os.Stat(outbox)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("outbox mode = %v, want 0600", info.Mode().Perm())
	}
	f, err := os.Open(outbox)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var tos []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var m map[string]string
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("line %q: %v", sc.Text(), err)
		}
		if m["subject"] != "Your sign-in code" || m["body"] != "line one\nline \"two\"" {
			t.Fatalf("line = %v", m)
		}
		at, err := time.Parse(time.RFC3339, m["at"])
		if err != nil || at.Before(before.Truncate(time.Second)) {
			t.Fatalf("at = %q (%v)", m["at"], err)
		}
		tos = append(tos, m["to"])
	}
	if strings.Join(tos, ",") != "ada@example.com,grace@example.com" {
		t.Fatalf("recipients = %q", tos)
	}
}

func TestMailFailsWhenTheOutboxCannotBeOpened(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, func(c *Config) { c.MailOutbox = filepath.Join(t.TempDir(), "missing-dir", "outbox") })
	if err := a.mail("ada@example.com", "S", "B"); err == nil {
		t.Fatal("mail to an outbox in a missing folder returned no error")
	}
}

func TestEmailStartRefusesWhatIsNotAnAddress(t *testing.T) {
	t.Parallel()
	sent := 0
	_, h := newDownAuth(t, func(c *Config) {
		c.Mail = func(_, _, _ string) error { sent++; return nil }
	})
	for name, body := range map[string]any{
		"no body":         nil,
		"empty object":    `{}`,
		"malformed":       `{"email":"ada@exam`,
		"wrong type":      `{"email":["ada@example.com"]}`,
		"not an address":  emailReq{Email: "ada"},
		"header injected": emailReq{Email: "ada@example.com\r\nBcc: eve@example.com"},
		"oversized":       emailReq{Email: strings.Repeat("a", 1<<20)},
	} {
		t.Run(name, func(t *testing.T) {
			rec := call(t, h, http.MethodPost, "/v1/auth/email/start", body)
			wantRefusal(t, rec, http.StatusBadRequest, "enter an email address")
		})
	}
	if sent != 0 {
		t.Fatalf("%d codes were mailed for refused requests", sent)
	}
}

func TestEmailStartWithoutAnOwnerOrASetupTokenPointsAtTheSetupLink(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, func(c *Config) {
		c.Mail = func(_, _, _ string) error { t.Error("a code was mailed"); return nil }
	})
	rec := call(t, h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: "ada@example.com", SetupToken: "wrong"})
	wantRefusal(t, rec, http.StatusForbidden, "open the setup link the broker printed to claim this workspace")
}

func TestEmailStartFailsWhenTheCodeCannotBeStored(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, func(c *Config) {
		c.Mail = func(_, _, _ string) error { t.Error("a code that was not stored was mailed"); return nil }
	})
	rec := call(t, h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: "ada@example.com", SetupToken: testSetupToken})
	wantStatus(t, rec, http.StatusInternalServerError)
}

func TestEmailFinishRefusesWhenNoCodeIsWaiting(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, func(c *Config) { c.MailOutbox = filepath.Join(t.TempDir(), "outbox") })
	for name, body := range map[string]any{
		"no body":   nil,
		"malformed": `{"email":`,
		"no code":   emailReq{Email: "ada@example.com"},
		"a code":    emailReq{Email: "ada@example.com", Code: "123456"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rec := call(t, h, http.MethodPost, "/v1/auth/email/finish", body)
			wantRefusal(t, rec, http.StatusUnauthorized, "that code expired; send a new one")
			if setCookie(t, rec, CookieName) != nil {
				t.Fatal("a refused code still set a session cookie")
			}
		})
	}
}

func TestClaimedByForgetsTheWorkspaceOnceTaken(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	a.mu.Lock()
	a.claimed["ada@example.com"] = testWorkspace
	a.mu.Unlock()
	if ws := a.claimedBy("grace@example.com"); ws != "" {
		t.Fatalf("another address claimed %q", ws)
	}
	if ws := a.claimedBy("ada@example.com"); ws != testWorkspace {
		t.Fatalf("claimedBy = %q, want %q", ws, testWorkspace)
	}
	if ws := a.claimedBy("ada@example.com"); ws != "" {
		t.Fatalf("second claimedBy = %q, want nothing", ws)
	}
}
