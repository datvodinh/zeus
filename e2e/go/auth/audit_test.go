package auth

import (
	"net/url"
	"strings"
	"testing"

	"example.com/app/e2e/stack"
)

// Every sign-in is in the workspace's audit with how and from where: GitHub, a passkey, an email code that still
// owes the passkey, a recovery code; a wrong passkey or code for a known person is a refusal; an added passkey,
// step-up and sign-out are written too. A try for nobody known writes nothing.
func TestSignInsAreAudited(t *testing.T) {
	gh := stack.StartFakeGitHub(t, stack.GitHubUser{ID: 7, Login: "dana-gh", Name: "Dana", Email: "dana@example.com"})
	b := stack.StartBroker(t, stack.Options{Env: gh.Env()})
	audit := func() []string {
		return b.Strings(`SELECT action || ' ' || coalesce(detail->>'method', '-') || ' ' || coalesce(detail->>'reason', '-') || ' ' || (detail->>'ip')
			FROM audit WHERE action LIKE 'auth.%' ORDER BY id`)
	}
	seen := 0
	want := func(what string, rows ...string) {
		t.Helper()
		got := audit()
		if strings.Join(got[seen:], "\n") != strings.Join(rows, "\n") {
			t.Fatalf("%s: audit has\n%s\nwant\n%s", what, strings.Join(got[seen:], "\n"), strings.Join(rows, "\n"))
		}
		seen = len(got)
	}

	// Claimed with GitHub, then a first passkey (with recovery codes) from the same browser.
	sh := newSheet(t, b)
	if u := sh.open("/v1/auth/github/start?setup=" + url.QueryEscape(b.SetupToken())); !strings.Contains(u.Fragment, "auth=ok") {
		t.Fatalf("GitHub claim ended at %s", u)
	}
	want("claimed with GitHub", "auth.sign_in github - 127.0.0.1")
	dana := sh.browser(nil)
	st, codes := dana.Register("", "")
	if st != 200 || len(codes) == 0 {
		t.Fatalf("first passkey %d %v", st, codes)
	}
	want("the first passkey", "auth.passkey_added passkey - 127.0.0.1")

	other := b.NewBrowser()
	other.Passkey = dana.Passkey
	if st := other.SignIn(); st != 200 {
		t.Fatalf("passkey sign-in %d", st)
	}
	want("a passkey sign-in", "auth.sign_in passkey - 127.0.0.1")
	forged := b.NewBrowser()
	forged.Passkey = dana.Passkey.Forged()
	if st := forged.SignIn(); st == 200 {
		t.Fatal("a forged passkey signed in")
	}
	stranger := b.NewBrowser()
	_, _ = stranger.Passkey.Create([]byte(`{"publicKey":{"challenge":"AAAA","user":{"id":"dXNlcg"}}}`))
	_ = stranger.SignIn()
	want("a forged passkey for Dana, then one for nobody", "auth.refused passkey passkey not recognized 127.0.0.1")

	mail := b.NewBrowser()
	mail.Passkey = dana.Passkey
	if st, body := mail.Post("/v1/auth/email/start", map[string]string{"email": "dana@example.com"}); st != 200 {
		t.Fatalf("email start %d %s", st, body)
	}
	code := b.MailCode("dana@example.com")
	wrongCode := "000000"
	if code == wrongCode {
		wrongCode = "111111"
	}
	if st, _ := mail.Post("/v1/auth/email/finish", map[string]string{"email": "dana@example.com", "code": wrongCode}); st != 401 {
		t.Fatalf("a wrong code: %d", st)
	}
	if st, _ := mail.Post("/v1/auth/email/finish", map[string]string{"email": "nobody@example.com", "code": "123456"}); st != 401 {
		t.Fatalf("a code for nobody: %d", st)
	}
	if st, body := mail.Post("/v1/auth/email/finish", map[string]string{"email": "dana@example.com", "code": code}); st != 200 || !strings.Contains(string(body), `"needPasskey":true`) {
		t.Fatalf("email finish %d %s", st, body)
	}
	if st := mail.SignIn(); st != 200 {
		t.Fatalf("the passkey after the email code %d", st)
	}
	want("an email code, then the passkey it owes",
		"auth.refused email that code is not right 127.0.0.1",
		"auth.first_factor email - 127.0.0.1",
		"auth.sign_in passkey - 127.0.0.1")

	lost := b.NewBrowser()
	if st, _ := lost.Post("/v1/auth/recover", map[string]string{"code": codes[0]}); st != 200 {
		t.Fatalf("recover %d", st)
	}
	want("a recovery code", "auth.sign_in recovery - 127.0.0.1")

	other.StepUp()
	if st, _ := other.Post("/v1/auth/logout", nil); st != 200 {
		t.Fatalf("logout %d", st)
	}
	want("step-up and sign-out", "auth.step_up passkey - 127.0.0.1", "auth.sign_out - - 127.0.0.1")

	if rows := b.Strings(`SELECT count(*)::text FROM audit WHERE action = 'auth.sign_in' AND detail->>'user_agent' = 'Go-http-client/1.1' AND actor LIKE 'u_%'`); len(rows) != 1 || rows[0] != "4" {
		t.Fatalf("sign-ins with the browser and the person: %v", rows)
	}
}
