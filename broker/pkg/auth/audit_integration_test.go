//go:build integration

package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
)

// heard records what OnSignIn was told.
type heard struct {
	mu  sync.Mutex
	got []SignIn
}

func (h *heard) listen(l *live) *heard {
	l.a.OnSignIn = func(_ context.Context, e SignIn) {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.got = append(h.got, e)
	}
	return h
}

// take returns what was heard since the last take, as "action method user reason".
func (h *heard) take() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, e := range h.got {
		out = append(out, strings.Join(strings.Fields(strings.Join([]string{e.Action, e.Method, e.UserID, e.Reason}, " ")), " "))
	}
	h.got = nil
	return out
}

func (h *heard) want(t *testing.T, what string, want ...string) {
	t.Helper()
	if got := h.take(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("%s: heard %q, want %q", what, got, want)
	}
}

// Every way of signing in tells OnSignIn, for the workspace's audit: a session that starts, a first factor that
// still owes the passkey, a refusal for a known person, an added passkey, step-up and sign-out. A try for nobody
// known tells nothing.
func TestOnSignInHearsEverySignIn(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	h := (&heard{}).listen(l)
	pk, session, codes := l.owner(t)
	ada := pk.userID
	h.want(t, "registering the first passkey", "auth.sign_in passkey "+ada)

	wantStatus(t, l.register(t, newPasskey(t), nil, session), http.StatusOK)
	h.want(t, "one more passkey where you are signed in", "auth.passkey_added passkey "+ada)

	wantStatus(t, l.login(t, pk), http.StatusOK)
	h.want(t, "a passkey sign-in", "auth.sign_in passkey "+ada)

	impostor := newPasskey(t)
	impostor.id, impostor.userID = pk.id, ada
	wantStatus(t, l.login(t, impostor), http.StatusUnauthorized)
	h.want(t, "another key for Ada's passkey", "auth.refused passkey "+ada+" passkey not recognized")
	nobody := newPasskey(t)
	nobody.userID = "u_nobody"
	wantStatus(t, l.login(t, nobody), http.StatusUnauthorized)
	h.want(t, "a passkey for nobody known")

	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/recover", map[string]string{"code": codes[0]}), http.StatusOK)
	h.want(t, "a recovery code", "auth.sign_in recovery "+ada)
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/recover", map[string]string{"code": "aaaa-bbbb-cccc"}), http.StatusUnauthorized)
	h.want(t, "a recovery code nobody has")

	l.exec(t, `UPDATE users SET email = $1`, "ada@example.com")
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/email/start", emailReq{Email: "ada@example.com"}), http.StatusOK)
	code := l.code(t, "ada@example.com")
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/email/finish", emailReq{Email: "ada@example.com", Code: wrong(code)}), http.StatusUnauthorized)
	h.want(t, "a wrong email code", "auth.refused email "+ada+" that code is not right")
	rec := call(t, l.h, http.MethodPost, "/v1/auth/email/finish", emailReq{Email: "ada@example.com", Code: code})
	wantStatus(t, rec, http.StatusOK)
	h.want(t, "an email code for an owner with a passkey", "auth.first_factor email "+ada)
	wantStatus(t, l.login(t, pk, setCookie(t, rec, CookieName)), http.StatusOK)
	h.want(t, "the passkey that finishes it", "auth.sign_in passkey "+ada)
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/email/finish", emailReq{Email: "grace@example.com", Code: "123456"}), http.StatusUnauthorized)
	h.want(t, "an email code for nobody known")

	opts, ceremony := l.begin(t, "/v1/auth/stepup/begin", nil, session)
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/stepup/finish", impostor.assertion(t, opts), session, ceremony), http.StatusUnauthorized)
	h.want(t, "a step-up with another key", "auth.refused passkey "+ada+" step-up passkey not accepted")
	opts, ceremony = l.begin(t, "/v1/auth/stepup/begin", nil, session)
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/stepup/finish", pk.assertion(t, opts), session, ceremony), http.StatusOK)
	h.want(t, "a step-up", "auth.step_up passkey "+ada)

	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/logout", nil, session), http.StatusOK)
	h.want(t, "signing out", "auth.sign_out "+ada)
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/logout", nil), http.StatusOK)
	h.want(t, "signing out with no session")
}

// The address is the connection's own, or the first X-Forwarded-For hop when the connection is from a trusted proxy.
func TestOnSignInHasTheAddressAndTheBrowser(t *testing.T) {
	t.Parallel()
	l := newLive(t, func(c *Config) { c.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")} })
	h := (&heard{}).listen(l)
	_, session, _ := l.owner(t)
	h.take()
	for _, c := range []struct{ remote, forwarded, want string }{
		{"203.0.113.7:5555", "", "203.0.113.7"},
		{"203.0.113.7:5555", "198.51.100.9", "203.0.113.7"},
		{"10.1.2.3:443", "198.51.100.9, 10.0.0.3", "198.51.100.9"},
		{"10.1.2.3:443", "", "10.1.2.3"},
		{"[2001:db8::1]:443", "198.51.100.9", "2001:db8::1"},
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/auth/logout", http.NoBody)
		req.AddCookie(session)
		req.RemoteAddr = c.remote
		req.Header.Set("User-Agent", "Safari/18")
		if c.forwarded != "" {
			req.Header.Set("X-Forwarded-For", c.forwarded)
		}
		l.h.ServeHTTP(httptest.NewRecorder(), req)
		h.mu.Lock()
		got := h.got
		h.got = nil
		h.mu.Unlock()
		if len(got) != 1 || got[0].IP != c.want || got[0].UserAgent != "Safari/18" {
			t.Fatalf("from %s forwarded %q: heard %+v, want the address %s", c.remote, c.forwarded, got, c.want)
		}
		session = l.session(t, got[0].UserID, true)
		h.take()
	}
}
