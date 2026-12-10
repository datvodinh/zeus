package auth

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The setup link's token and a passkey claim a new broker: the owner is made with the passkey, gets a full session and
// eight recovery codes, and owes no passkey step.
func TestPasskeyClaim(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	owner := b.NewBrowser()
	if s := owner.State(); s["setup"] != true || s["signedIn"] != false {
		t.Fatalf("fresh broker: %v", s)
	}
	st, codes := owner.Register("", b.SetupToken())
	if st != http.StatusOK || len(codes) != 8 {
		t.Fatalf("passkey claim: %d %v", st, codes)
	}
	s := owner.State()
	if s["setup"] != false || s["signedIn"] != true || s["passkeys"] != float64(1) || s["recoveryCodes"] != float64(8) {
		t.Fatalf("after the claim: %v", s)
	}
	if s["needPasskey"] == true {
		t.Fatalf("a passkey claim still owes the passkey step: %v", s)
	}
	owner.Open().Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}})

	// The passkey signs the owner in again on another browser, with no email.
	again := b.NewBrowser()
	again.Passkey = owner.Passkey
	if st := again.SignIn(); st != http.StatusOK {
		t.Fatalf("passkey sign-in after the claim: %d", st)
	}
}

// No open sign-up: a passkey without the setup token, with a wrong one, or with the right one once the broker has its
// owner, makes nobody.
func TestPasskeyClaimRefusedWithoutToken(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	for _, tok := range []string{"", "wrong-token", b.SetupToken() + "x"} {
		if st, _ := b.NewBrowser().Register("Mallory", tok); st != http.StatusForbidden {
			t.Fatalf("claim with token %q: %d", tok, st)
		}
	}
	if s := b.NewBrowser().State(); s["setup"] != true {
		t.Fatalf("a refused claim changed the broker: %v", s)
	}
	if st, _ := b.NewBrowser().Register("Dana", b.SetupToken()); st != http.StatusOK {
		t.Fatalf("the owner's claim: %d", st)
	}
	for _, tok := range []string{"", b.SetupToken()} {
		late := b.NewBrowser()
		st, body := late.Post("/v1/auth/register/begin", map[string]string{"name": "Mallory", "setupToken": tok})
		if st != http.StatusForbidden || !strings.Contains(string(body), "already has an owner") {
			t.Fatalf("a claim once owned, token %q: %d %s", tok, st, body)
		}
		if s := late.State(); s["signedIn"] != false {
			t.Fatalf("a refused claim signed in: %v", s)
		}
	}
}

// An owner who claimed with an email code and has no passkey on this device takes recovery codes instead: once, while
// signed in, and never once a passkey exists. Adding a passkey later keeps those codes.
func TestRecoveryCodesWithoutPasskey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	owner := emailClaim(t, b, "dana@example.com")
	if s := owner.State(); s["passkeys"] != float64(0) || s["recoveryCodes"] != float64(0) {
		t.Fatalf("an email claim: %v", s)
	}
	if st, _ := b.NewBrowser().Post("/v1/auth/recovery/new", nil); st != http.StatusUnauthorized {
		t.Fatalf("recovery codes with no session: %d", st)
	}
	codes := newRecoveryCodes(t, owner, http.StatusOK)
	if len(codes) != 8 {
		t.Fatalf("recovery codes: %v", codes)
	}
	if s := owner.State(); s["recoveryCodes"] != float64(8) || s["passkeys"] != float64(0) {
		t.Fatalf("after the codes: %v", s)
	}
	newRecoveryCodes(t, owner, http.StatusConflict)

	lost := b.NewBrowser()
	if st, _ := lost.Post("/v1/auth/recover", map[string]string{"code": codes[0]}); st != http.StatusOK {
		t.Fatalf("a recovery code: %d", st)
	}
	lost.Open().Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}})

	if st, more := owner.Register("", ""); st != http.StatusOK || len(more) != 0 {
		t.Fatalf("the first passkey after recovery codes: %d %v", st, more)
	}
	if s := owner.State(); s["passkeys"] != float64(1) || s["recoveryCodes"] != float64(7) {
		t.Fatalf("after the passkey: %v", s)
	}
	newRecoveryCodes(t, owner, http.StatusConflict)
}

// A passkey owner gets codes with the passkey and cannot ask for more.
func TestRecoveryCodesRefusedWithPasskey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	owner := b.NewBrowser()
	if st, _ := owner.Register("", b.SetupToken()); st != http.StatusOK {
		t.Fatalf("claim: %d", st)
	}
	newRecoveryCodes(t, owner, http.StatusConflict)
}

func emailClaim(t *testing.T, b *stack.Broker, email string) *stack.Browser {
	t.Helper()
	br := b.NewBrowser()
	if st, body := br.Post("/v1/auth/email/start", map[string]string{"email": email, "setupToken": b.SetupToken()}); st != http.StatusOK {
		t.Fatalf("email start: %d %s", st, body)
	}
	if st, body := br.Post("/v1/auth/email/finish", map[string]string{"email": email, "code": b.MailCode(email)}); st != http.StatusOK {
		t.Fatalf("email finish: %d %s", st, body)
	}
	return br
}

func newRecoveryCodes(t *testing.T, br *stack.Browser, want int) []string {
	t.Helper()
	st, body := br.Post("/v1/auth/recovery/new", nil)
	if st != want {
		t.Fatalf("recovery codes: want %d, got %d %s", want, st, body)
	}
	var out struct {
		RecoveryCodes []string `json:"recoveryCodes"`
	}
	_ = json.Unmarshal(body, &out)
	return out.RecoveryCodes
}
