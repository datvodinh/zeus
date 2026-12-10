package auth

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"example.com/app/e2e/stack"
)

// A broker with no mail server and no outbox offers no email sign-in: the state says so, and a code is never made,
// even with the setup token. The owner claims with a passkey instead.
func TestEmailSignInOffWithoutMail(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{NoMailOutbox: true})
	anon := b.NewBrowser()
	if p, _ := anon.State()["providers"].(map[string]any); p["email"] != false {
		t.Fatalf("providers without mail: %v", p)
	}
	st, body := anon.Post("/v1/auth/email/start", map[string]string{"email": "dana@example.com", "setupToken": b.SetupToken()})
	if st != http.StatusNotFound {
		t.Fatalf("email start without mail: %d %s", st, body)
	}
	if st, body := anon.Post("/v1/auth/email/finish", map[string]string{"email": "dana@example.com", "code": "123456"}); st != http.StatusNotFound {
		t.Fatalf("email finish without mail: %d %s", st, body)
	}
	if _, err := os.Stat(filepath.Join(b.DataDir, "mail-outbox.jsonl")); !os.IsNotExist(err) {
		t.Fatalf("an outbox was written with the outbox off: %v", err)
	}
	if s := anon.State(); s["setup"] != true {
		t.Fatalf("a refused email claimed the broker: %v", s)
	}
	if st, _ := b.NewBrowser().Register("", b.SetupToken()); st != http.StatusOK {
		t.Fatalf("passkey claim without mail: %d", st)
	}
}

// With the outbox setting on (BROKER_MAIL_OUTBOX=1, as the e2e kit runs every broker), email sign-in is on and the
// code is written to the data folder for the operator.
func TestEmailSignInOnWithOutbox(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	if p, _ := b.NewBrowser().State()["providers"].(map[string]any); p["email"] != true {
		t.Fatalf("providers with the outbox: %v", p)
	}
	owner := emailClaim(t, b, "dana@example.com")
	if s := owner.State(); s["signedIn"] != true {
		t.Fatalf("email claim with the outbox: %v", s)
	}
}
