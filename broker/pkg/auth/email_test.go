package auth

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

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

func TestMailWithNothingConfiguredFails(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	if err := a.mail("ada@example.com", "S", "B"); err == nil || err.Error() != "no mail configured" {
		t.Fatalf("mail = %v, want no mail configured", err)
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
