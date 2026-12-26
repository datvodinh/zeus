package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckRefusesARequestWithoutAUsableSession(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	cases := map[string][]*http.Cookie{
		"no cookie":              nil,
		"empty cookie":           {{Name: CookieName, Value: ""}},
		"cookie nobody has":      {{Name: CookieName, Value: "unknown"}},
		"cookie of another name": {{Name: "session", Value: "x"}},
	}
	for name, cookies := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
			for _, c := range cookies {
				req.AddCookie(c)
			}
			if id, ok := a.Check(req); ok || id.UserID != "" {
				t.Fatalf("Check = %+v, %v; want no identity", id, ok)
			}
		})
	}
}

func TestSessionEndpointsRefuseWithoutASession(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, nil)
	for _, path := range []string{
		"/v1/auth/stepup/begin", "/v1/auth/stepup/finish", "/v1/auth/device/enroll", "/v1/auth/device/begin",
		"/v1/auth/device/finish", "/v1/auth/native/ticket", "/v1/auth/native/handback",
	} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			wantRefusal(t, call(t, h, http.MethodPost, path, nil), http.StatusUnauthorized, "sign in first")
			stale := &http.Cookie{Name: CookieName, Value: "stale"}
			wantRefusal(t, call(t, h, http.MethodPost, path, nil, stale), http.StatusUnauthorized, "sign in first")
		})
	}
}

func TestRegisterBeginWithTheSetupTokenOffersAPasskeyForTheNewOwner(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, nil)
	cases := []struct{ name, sent, want string }{
		{"the name given", "  Ada  ", "Ada"},
		{"no name", "", "Owner"},
		{"a blank name", "   ", "Owner"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rec := call(t, h, http.MethodPost, "/v1/auth/register/begin", registerReq{Name: tc.sent, SetupToken: " " + testSetupToken + " "})
			wantStatus(t, rec, http.StatusOK)
			pk, _ := decodeBody(t, rec)["publicKey"].(map[string]any)
			u, _ := pk["user"].(map[string]any)
			if u["name"] != tc.want {
				t.Fatalf("user name = %v, want %q", u["name"], tc.want)
			}
			sel, _ := pk["authenticatorSelection"].(map[string]any)
			if sel["residentKey"] != "required" {
				t.Fatalf("residentKey = %v, want required", sel["residentKey"])
			}
			if setCookie(t, rec, "app_ceremony") == nil {
				t.Fatal("no ceremony cookie")
			}
		})
	}
}

func TestRegisterBeginRefusesAWrongSetupToken(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, nil)
	for name, body := range map[string]any{
		"wrong token":    registerReq{SetupToken: "nope"},
		"no token":       registerReq{Name: "Ada"},
		"no body":        nil,
		"malformed body": `{"setupToken":`,
		"wrong type":     `{"setupToken":12}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rec := call(t, h, http.MethodPost, "/v1/auth/register/begin", body)
			wantRefusal(t, rec, http.StatusForbidden, "the setup token is wrong")
			if setCookie(t, rec, "app_ceremony") != nil {
				t.Fatal("a refused registration still got a ceremony cookie")
			}
		})
	}
}

func TestFinishingACeremonyThatWasNotStartedIsRefused(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, nil)
	for _, path := range []string{"/v1/auth/register/finish", "/v1/auth/login/finish"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			wantRefusal(t, call(t, h, http.MethodPost, path, `{}`), http.StatusBadRequest, "start again")
			unknown := &http.Cookie{Name: "app_ceremony", Value: "never-issued"}
			wantRefusal(t, call(t, h, http.MethodPost, path, `{}`, unknown), http.StatusBadRequest, "start again")
		})
	}
}

func TestAnExpiredCeremonyIsRefusedAndSweptByTheNextSave(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	old := a.save(ceremony{userID: "u_old"})
	swept := a.save(ceremony{userID: "u_swept"})
	a.mu.Lock()
	for _, id := range []string{old, swept} {
		c := a.ceremonies[id]
		c.expires = time.Now().Add(-time.Second)
		a.ceremonies[id] = c
	}
	a.mu.Unlock()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", http.NoBody)
	req.AddCookie(&http.Cookie{Name: "app_ceremony", Value: old})
	if _, ok := a.take(req); ok {
		t.Fatal("an expired ceremony was accepted")
	}
	a.save(ceremony{userID: "u_new"})
	a.mu.Lock()
	_, kept := a.ceremonies[swept]
	n := len(a.ceremonies)
	a.mu.Unlock()
	if kept || n != 1 {
		t.Fatalf("after a save, expired kept = %v and %d ceremonies are held; want only the new one", kept, n)
	}
}

func TestRecoverRefusesACodeThatIsNotThere(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, nil)
	for name, body := range map[string]any{"unknown code": map[string]string{"code": "aaaa-bbbb-cccc"}, "no body": nil, "malformed": `{"code"`} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rec := call(t, h, http.MethodPost, "/v1/auth/recover", body)
			wantRefusal(t, rec, http.StatusUnauthorized, "that recovery code is not valid")
			if setCookie(t, rec, CookieName) != nil {
				t.Fatal("a refused recovery still set a session cookie")
			}
		})
	}
}

func TestLogoutClearsTheCookieEvenWithoutASession(t *testing.T) {
	t.Parallel()
	a, h := newDownAuth(t, nil)
	a.OnSignOut = func(string) { t.Error("OnSignOut ran for a session that does not exist") }
	for name, cookies := range map[string][]*http.Cookie{"no cookie": nil, "unknown cookie": {{Name: CookieName, Value: "gone"}}} {
		t.Run(name, func(t *testing.T) {
			rec := call(t, h, http.MethodPost, "/v1/auth/logout", nil, cookies...)
			wantStatus(t, rec, http.StatusOK)
			if decodeBody(t, rec)["ok"] != true {
				t.Fatalf("body = %s", rec.Body.String())
			}
			c := setCookie(t, rec, CookieName)
			if c == nil || c.Value != "" || c.MaxAge >= 0 || c.Path != "/" {
				t.Fatalf("session cookie = %+v, want it cleared", c)
			}
		})
	}
}

// Bug: while the database did not answer, an app was told that nobody is signed in and that the server has no owner yet. It
// wiped what it had and showed the sign-in page.
// Property: whoever brings a session is never told that they are not signed in because nobody can look it up.
func TestADatabaseThatIsAwaySignsNobodyOut(t *testing.T) {
	t.Parallel()
	a, h := newDownAuth(t, nil)
	mine := a.Require(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("a request went on that nobody could check") }))
	session := &http.Cookie{Name: CookieName, Value: "hers"}
	wantStatus(t, call(t, h, http.MethodGet, "/v1/auth/state", nil, session), http.StatusServiceUnavailable)
	wantStatus(t, call(t, mine, http.MethodGet, "/v1/projects", nil, session), http.StatusServiceUnavailable)
	wantStatus(t, call(t, mine, http.MethodGet, "/v1/projects", nil), http.StatusUnauthorized)
}

func TestStateWithoutASessionListsTheProvidersTheBrokerOffers(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name                 string
		edit                 func(*Config)
		email, github, apple bool
	}{
		{"no mail: passkeys only", nil, false, false, false},
		{"smtp", func(c *Config) { c.Mail = func(_, _, _ string) error { return nil } }, true, false, false},
		{"outbox", func(c *Config) { c.MailOutbox = "/tmp/outbox" }, true, false, false},
		{"github", func(c *Config) { c.GitHub.ClientID = "gh" }, false, true, false},
		{"apple", func(c *Config) { c.Apple.ClientID = "ap" }, false, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, h := newTestAuth(t, emptyDB{}, tc.edit)
			rec := call(t, h, http.MethodGet, "/v1/auth/state", nil)
			wantStatus(t, rec, http.StatusOK)
			out := decodeBody(t, rec)
			p, _ := out["providers"].(map[string]any)
			if p["email"] != tc.email || p["github"] != tc.github || p["apple"] != tc.apple {
				t.Fatalf("providers = %v", p)
			}
			if out["signedIn"] != false || out["name"] != "" {
				t.Fatalf("state = %v, want signed out", out)
			}
			if _, has := out["needPasskey"]; has {
				t.Fatalf("state = %v, want no needPasskey", out)
			}
		})
	}
}
