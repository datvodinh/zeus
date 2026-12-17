package auth

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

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
