package auth

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// With no mail server and no outbox, email sign-in is refused before the database is asked (the test's is down).
func TestEmailSignInIsOffWithoutMail(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, nil)
	for _, path := range []string{"/v1/auth/email/start", "/v1/auth/email/finish"} {
		rec := call(t, h, http.MethodPost, path, emailReq{Email: "ada@example.com", Code: "123456", SetupToken: testSetupToken})
		wantStatus(t, rec, http.StatusNotFound)
		if !strings.Contains(rec.Body.String(), "not set up") {
			t.Fatalf("%s: %s", path, rec.Body.String())
		}
	}
}

// An owner-link token the broker does not know is refused at the start, before any user is read.
func TestAWrongOwnerLinkIsRefused(t *testing.T) {
	t.Parallel()
	for name, edit := range map[string]func(*Config){
		"no owner links": nil,
		"wrong token": func(c *Config) {
			c.Recover = func(_ context.Context, token string, _ bool) (string, bool) { return "u1", token == "right" }
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, h := newDownAuth(t, edit)
			rec := call(t, h, http.MethodPost, "/v1/auth/register/begin", registerReq{RecoverToken: "wrong"})
			wantStatus(t, rec, http.StatusForbidden)
			if !strings.Contains(rec.Body.String(), "owner-link") {
				t.Fatalf("refusal: %s", rec.Body.String())
			}
		})
	}
}
