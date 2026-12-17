//go:build integration

package auth

import (
	"errors"
	"net/http"
	"testing"
)

func wrong(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func TestEmailStartRefusals(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	for name, email := range map[string]string{"no address": "", "no at sign": "ada.example.com", "no dot after it": "ada@localhost", "a space": "ada lovelace@example.com", "angle brackets": "<ada@example.com>"} {
		rec := call(t, l.h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: email, SetupToken: testSetupToken})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", name, rec.Code)
		}
	}
	rec := call(t, l.h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: "ada@example.com", SetupToken: "not the token"})
	wantStatus(t, rec, http.StatusForbidden)
	if l.mailed() != 0 {
		t.Fatalf("%d mails sent for refused requests", l.mailed())
	}
}

func TestEmailStartSaysSoWhenTheCodeCannotBeSent(t *testing.T) {
	t.Parallel()
	l := newLive(t, func(c *Config) {
		c.Mail = func(string, string, string) error { return errors.New("smtp is down") }
	})
	rec := call(t, l.h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: "ada@example.com", SetupToken: testSetupToken})
	wantStatus(t, rec, http.StatusBadGateway)
}

func TestAnOwnerWithAPasskeySignsInByEmailOnlyAsFarAsThePasskey(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	l.owner(t)
	l.exec(t, `UPDATE users SET email = $1`, "ada@example.com")
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: "ada@example.com"}), http.StatusOK)

	rec := call(t, l.h, http.MethodPost, "/v1/auth/email/finish", emailReq{Email: "ada@example.com", Code: l.code(t, "ada@example.com")})

	wantStatus(t, rec, http.StatusOK)
	if body := decodeBody(t, rec); body["needPasskey"] != true {
		t.Fatalf("finish = %v, want the passkey still owed", body)
	}
	if _, ok := l.identity(t, setCookie(t, rec, CookieName)); ok {
		t.Fatal("the email code alone signed in an owner who has a passkey")
	}
}
