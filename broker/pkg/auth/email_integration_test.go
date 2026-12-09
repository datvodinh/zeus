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

func TestTheSetupLinksOwnerSignsUpWithAnEmailCode(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	rec := call(t, l.h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: " Ada.Lovelace@Example.com ", SetupToken: testSetupToken})
	wantStatus(t, rec, http.StatusOK)
	if l.mailed() != 1 {
		t.Fatalf("%d mails sent, want one code", l.mailed())
	}
	code := l.code(t, "ada.lovelace@example.com")
	if n := l.count(t, `SELECT count(*) FROM email_codes WHERE position($1::bytea in code_hash) > 0`, []byte(code)); n != 0 {
		t.Fatal("the code is stored as it is")
	}

	rec = call(t, l.h, http.MethodPost, "/v1/auth/email/finish", emailReq{Email: "ada.lovelace@example.com", Code: " " + code + " "})
	wantStatus(t, rec, http.StatusOK)
	if body := decodeBody(t, rec); body["ok"] != true || body["needPasskey"] != false {
		t.Fatalf("finish = %v, want a full session for an owner with no passkey", body)
	}
	id, ok := l.identity(t, setCookie(t, rec, CookieName))
	if !ok || id.Name != "Ada" || id.Workspace != testWorkspace {
		t.Fatalf("identity = %+v, %v; want Ada, owner of the claimed workspace", id, ok)
	}
	if n := l.count(t, `SELECT count(*) FROM users WHERE email = $1 AND workspace_id = $2`, "ada.lovelace@example.com", testWorkspace); n != 1 {
		t.Fatalf("%d owners with that address, want 1", n)
	}

	again := call(t, l.h, http.MethodPost, "/v1/auth/email/finish", emailReq{Email: "ada.lovelace@example.com", Code: code})
	wantStatus(t, again, http.StatusUnauthorized)
	if setCookie(t, again, CookieName) != nil {
		t.Fatal("a code that was used signed in a second time")
	}
}

func TestEmailStartAnswersTheSameForAnAddressItDoesNotKnowAndMailsNothing(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	l.addUser(t, "Ada", "ada@example.com", testWorkspace)

	known := call(t, l.h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: "ada@example.com"})
	unknown := call(t, l.h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: "mallory@example.com"})

	wantStatus(t, known, http.StatusOK)
	wantStatus(t, unknown, http.StatusOK)
	if known.Body.String() != unknown.Body.String() {
		t.Fatalf("answers differ: %q and %q tell whose address it is", known.Body.String(), unknown.Body.String())
	}
	if l.mailed() != 1 {
		t.Fatalf("%d mails sent, want only the owner's", l.mailed())
	}
	rec := call(t, l.h, http.MethodPost, "/v1/auth/email/finish", emailReq{Email: "mallory@example.com", Code: "123456"})
	wantStatus(t, rec, http.StatusUnauthorized)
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

func TestAnEmailCodeStopsWorkingAfterFiveWrongTries(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	l.addUser(t, "Ada", "ada@example.com", testWorkspace)
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: "ada@example.com"}), http.StatusOK)
	code := l.code(t, "ada@example.com")
	for range 5 {
		rec := call(t, l.h, http.MethodPost, "/v1/auth/email/finish", emailReq{Email: "ada@example.com", Code: wrong(code)})
		wantStatus(t, rec, http.StatusUnauthorized)
	}
	rec := call(t, l.h, http.MethodPost, "/v1/auth/email/finish", emailReq{Email: "ada@example.com", Code: code})
	wantStatus(t, rec, http.StatusUnauthorized)
	if setCookie(t, rec, CookieName) != nil {
		t.Fatal("the right code signed in after five wrong tries")
	}

	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: "ada@example.com"}), http.StatusOK)
	rec = call(t, l.h, http.MethodPost, "/v1/auth/email/finish", emailReq{Email: "ada@example.com", Code: l.code(t, "ada@example.com")})
	wantStatus(t, rec, http.StatusOK)
}

func TestAnEmailCodeExpires(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	l.addUser(t, "Ada", "ada@example.com", testWorkspace)
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: "ada@example.com"}), http.StatusOK)
	if n := l.count(t, `SELECT count(*) FROM email_codes WHERE email = $1 AND expires_at BETWEEN now() + interval '9 minutes' AND now() + interval '10 minutes'`, "ada@example.com"); n != 1 {
		t.Fatal("the code does not last ten minutes")
	}
	l.exec(t, `UPDATE email_codes SET expires_at = now() - interval '1 second' WHERE email = $1`, "ada@example.com")
	rec := call(t, l.h, http.MethodPost, "/v1/auth/email/finish", emailReq{Email: "ada@example.com", Code: l.code(t, "ada@example.com")})
	wantStatus(t, rec, http.StatusUnauthorized)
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
