package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestClaimAsksOnlyForARealToken(t *testing.T) {
	t.Parallel()
	var asked []string
	a, _ := newDownAuth(t, func(c *Config) {
		c.Claim = func(_ context.Context, token string) (string, bool) {
			asked = append(asked, token)
			return "ws_x", token == "good"
		}
	})
	cases := []struct {
		token string
		ws    string
		ok    bool
	}{
		{"good", "ws_x", true},
		{"  good\n", "ws_x", true},
		{"bad", "ws_x", false},
		{"", "", false},
		{"   ", "", false},
	}
	for _, tc := range cases {
		if ws, ok := a.claim(t.Context(), tc.token); ws != tc.ws || ok != tc.ok {
			t.Errorf("claim(%q) = %q, %v; want %q, %v", tc.token, ws, ok, tc.ws, tc.ok)
		}
	}
	if len(asked) != 3 || asked[1] != "good" {
		t.Fatalf("Claim was asked %q; want the three non-blank tokens, trimmed", asked)
	}
}

func TestClaimWithoutAClaimFunctionClaimsNothing(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, func(c *Config) { c.Claim = nil })
	if ws, ok := a.claim(t.Context(), testSetupToken); ok || ws != "" {
		t.Fatalf("claim = %q, %v; want nothing", ws, ok)
	}
}

func TestUnclaimedIsFalseWhenTheOwnerCannotBeLookedUp(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	for _, ws := range []string{"", testWorkspace} {
		if a.unclaimed(t.Context(), ws) {
			t.Errorf("unclaimed(%q) = true with the database down", ws)
		}
	}
}

func TestTextAndPtextTreatEmptyAsAbsent(t *testing.T) {
	t.Parallel()
	if got := ptext(""); got.Valid {
		t.Fatalf("ptext(\"\") = %+v, want NULL", got)
	}
	if got := ptext("a"); !got.Valid || got.String != "a" {
		t.Fatalf("ptext(a) = %+v", got)
	}
	if got := text(pgtype.Text{String: "hidden", Valid: false}); got != "" {
		t.Fatalf("text(NULL) = %q, want empty", got)
	}
	if got := text(pgtype.Text{String: "a", Valid: true}); got != "a" {
		t.Fatalf("text(a) = %q", got)
	}
}

func stateRequest(t *testing.T, cookie string) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "app_oauth", Value: cookie})
	}
	return req
}

func TestTakeStateReturnsWhatTheStartSavedOnce(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	id := a.newState(oauthState{provider: "github", setup: "tok", connect: true, userID: "u_1", native: testScheme})
	st, ok := a.takeState(stateRequest(t, id), id, "github")
	if !ok || st.setup != "tok" || !st.connect || st.userID != "u_1" || st.native != testScheme {
		t.Fatalf("takeState = %+v, %v", st, ok)
	}
	if _, ok := a.takeState(stateRequest(t, id), id, "github"); ok {
		t.Fatal("the same state was taken twice")
	}
}

func TestTakeStateRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		cookie   func(id string) string
		param    func(id string) string
		provider string
		expired  bool
	}{
		{name: "no cookie", cookie: func(string) string { return "" }, param: func(id string) string { return id }, provider: "github"},
		{name: "cookie of another sign-in", cookie: func(string) string { return "other" }, param: func(id string) string { return id }, provider: "github"},
		{name: "state the cookie does not name", cookie: func(id string) string { return id }, param: func(string) string { return "forged" }, provider: "github"},
		{name: "unknown state", cookie: func(string) string { return "x" }, param: func(string) string { return "x" }, provider: "github"},
		{name: "empty state", cookie: func(string) string { return "" }, param: func(string) string { return "" }, provider: "github"},
		{name: "another provider", cookie: func(id string) string { return id }, param: func(id string) string { return id }, provider: "apple"},
		{name: "expired", cookie: func(id string) string { return id }, param: func(id string) string { return id }, provider: "github", expired: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a, _ := newDownAuth(t, nil)
			id := a.newState(oauthState{provider: "github"})
			if tc.expired {
				a.mu.Lock()
				st := a.oauth[id]
				st.expires = time.Now().Add(-time.Second)
				a.oauth[id] = st
				a.mu.Unlock()
			}
			if st, ok := a.takeState(stateRequest(t, tc.cookie(id)), tc.param(id), tc.provider); ok {
				t.Fatalf("takeState = %+v, true; want a refusal", st)
			}
		})
	}
}

func TestAStateAskedForByTheWrongProviderIsUsedUp(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	id := a.newState(oauthState{provider: "github"})
	if _, ok := a.takeState(stateRequest(t, id), id, "apple"); ok {
		t.Fatal("apple took a github state")
	}
	if _, ok := a.takeState(stateRequest(t, id), id, "github"); ok {
		t.Fatal("a state stayed usable after a refused take")
	}
}

func TestNewStateSweepsExpiredStates(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	old := a.newState(oauthState{provider: "github"})
	a.mu.Lock()
	st := a.oauth[old]
	st.expires = time.Now().Add(-time.Second)
	a.oauth[old] = st
	a.mu.Unlock()
	fresh := a.newState(oauthState{provider: "github"})
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, kept := a.oauth[old]; kept || len(a.oauth) != 1 {
		t.Fatalf("held states = %d, old kept = %v; want only %q", len(a.oauth), kept, fresh)
	}
}

func TestBackRedirectsToTheAppWithTheResultInTheFragment(t *testing.T) {
	t.Parallel()
	for _, public := range []string{testOrigin, testOrigin + "/", testOrigin + "///"} {
		a, _ := newDownAuth(t, func(c *Config) { c.PublicURL = public })
		rec := httptest.NewRecorder()
		a.back(rec, stateRequest(t, ""), "error:that GitHub account belongs to someone else")
		wantStatus(t, rec, http.StatusSeeOther)
		want := testOrigin + "/#auth=error%3Athat+GitHub+account+belongs+to+someone+else"
		if got := rec.Header().Get("Location"); got != want {
			t.Errorf("PublicURL %q: Location = %q, want %q", public, got, want)
		}
		if got := a.redirectURI("github"); got != testOrigin+"/v1/auth/github/callback" {
			t.Errorf("PublicURL %q: redirectURI = %q", public, got)
		}
	}
}

func TestStateCookieIsScopedToTheAuthRoutes(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, func(c *Config) { c.Secure = false })
	rec := httptest.NewRecorder()
	a.stateCookie(rec, "sid", http.SameSiteLaxMode)
	c := setCookie(t, rec, "app_oauth")
	if c == nil || c.Value != "sid" || c.Path != "/v1/auth/" || !c.HttpOnly || c.Secure || c.MaxAge != 600 || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("state cookie = %+v", c)
	}
}
