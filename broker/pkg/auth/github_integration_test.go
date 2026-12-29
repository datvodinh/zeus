//go:build integration

package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// githubSignIn is a broker whose GitHub knows Ada (7) and Eve (8), by the codes "ada" and "eve".
func githubSignIn(t *testing.T) *live {
	t.Helper()
	gh := newFakeGitHub(t)
	gh.grant("ada", "gho_ada", `{"id":7,"login":"ada-gh"}`)
	gh.grant("eve", "gho_eve", `{"id":8,"login":"eve-gh"}`)
	gh.grant("app", "ghu_ada", `{"id":7,"login":"ada-gh"}`)
	return newLive(t, func(c *Config) { c.GitHub = gh.config() })
}

// through goes to GitHub and back with code, and returns GitHub's address and the broker's last answer.
func (l *live) through(t *testing.T, code, query string, cookies ...*http.Cookie) (*url.URL, *httptest.ResponseRecorder) {
	t.Helper()
	start := call(t, l.h, http.MethodGet, "/v1/auth/github/start"+query, nil, cookies...)
	wantStatus(t, start, http.StatusFound)
	at, err := url.Parse(start.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	c := setCookie(t, start, "app_oauth")
	return at, call(t, l.h, http.MethodGet, "/v1/auth/github/callback?state="+c.Value+"&code="+code, nil, append(cookies, c)...)
}

func (l *live) stepUp(t *testing.T, pk *passkey, session *http.Cookie) {
	t.Helper()
	opts, ceremony := l.begin(t, "/v1/auth/stepup/begin", nil, session)
	wantStatus(t, call(t, l.h, http.MethodPost, "/v1/auth/stepup/finish", pk.assertion(t, opts), session, ceremony), http.StatusOK)
}

func TestGitHubAloneSignsInAnOwnerWhoHasAPasskey(t *testing.T) {
	t.Parallel()
	l := githubSignIn(t)
	pk, session, _ := l.owner(t)
	l.stepUp(t, pk, session)
	if _, rec := l.through(t, "ada", "", session); authResult(t, rec) != "linked:github" {
		t.Fatalf("link = %q", authResult(t, rec))
	}
	_, rec := l.through(t, "ada", "")
	if got := authResult(t, rec); got != "ok" {
		t.Fatalf("sign-in = %q", got)
	}
	c := setCookie(t, rec, CookieName)
	if id, ok := l.identity(t, c); !ok || id.UserID != pk.userID {
		t.Fatalf("identity = %+v, %v", id, ok)
	}
	if left := time.Until(c.Expires); left < 399*24*time.Hour {
		t.Fatalf("the cookie lasts %v", left)
	}
}

func TestLinkingGitHubNeedsTheOwnerToConfirm(t *testing.T) {
	t.Parallel()
	l := githubSignIn(t)
	kept := ""
	l.a.OnGitHubToken = func(_ context.Context, _, token string) error { kept = token; return nil }
	pk, session, _ := l.owner(t)
	for _, query := range []string{"", "?connect=1"} {
		if _, rec := l.through(t, "eve", query, session); authResult(t, rec) != "error:"+notConfirmed {
			t.Fatalf("%q = %q", query, authResult(t, rec))
		}
	}
	if _, rec := l.through(t, "eve", ""); !strings.HasPrefix(authResult(t, rec), "error:the GitHub account eve-gh isn't linked") {
		t.Fatalf("sign-in = %q", authResult(t, rec))
	}
	l.stepUp(t, pk, session)
	if _, rec := l.through(t, "app", "?connect=1", session); authResult(t, rec) != "linked:github" || kept != "" {
		t.Fatalf("the sign-in App's token: %q, kept %q", authResult(t, rec), kept)
	}
	if _, rec := l.through(t, "ada", "?connect=1", session); authResult(t, rec) != "linked:github" || kept != "gho_ada" {
		t.Fatalf("an OAuth App's token: %q, kept %q", authResult(t, rec), kept)
	}
}

func TestAnAppsSignInDoesNotLinkToTheBrowsersOwnSession(t *testing.T) {
	t.Parallel()
	l := githubSignIn(t)
	uid := l.addUser(t, "Grace", "", testWorkspace)
	browser := l.session(t, uid, true)
	_, rec := l.through(t, "eve", "?native="+testScheme, browser)
	if got := nativeResult(t, rec).Get("result"); !strings.HasPrefix(got, "error:the GitHub account eve-gh isn't linked") {
		t.Fatalf("an app's sign-in in a signed-in browser = %q", got)
	}
	_, rec = l.through(t, "ada", "?native="+testScheme, browser, &http.Cookie{Name: enteredCookie, Value: "1"})
	if got := nativeResult(t, rec).Get("result"); got != "linked:github" {
		t.Fatalf("an app that entered with its session = %q", got)
	}
}

func TestAfterAnUnknownAccountGitHubAsksWhichOne(t *testing.T) {
	t.Parallel()
	l := githubSignIn(t)
	l.addUser(t, "Grace", "", testWorkspace)
	at, rec := l.through(t, "eve", "")
	if at.Query().Has("prompt") {
		t.Fatalf("the first try asks which account: %s", at)
	}
	other := setCookie(t, rec, otherAccountCookie)
	if other == nil {
		t.Fatal("nothing remembers the unknown account")
	}
	if at, _ = l.through(t, "eve", "", other); at.Query().Get("prompt") != "select_account" {
		t.Fatalf("the next try = %s", at)
	}
}

func TestASessionInUseDoesNotEnd(t *testing.T) {
	t.Parallel()
	l := newLive(t, nil)
	uid := l.addUser(t, "Grace", "", testWorkspace)
	session := l.session(t, uid, true)
	open := func(c *http.Cookie) *http.Cookie {
		return setCookie(t, call(t, l.h, http.MethodGet, "/v1/auth/state", nil, c), CookieName)
	}
	if open(session) != nil {
		t.Fatal("a session of today was written again")
	}
	l.exec(t, `UPDATE web_sessions SET expires_at = now() + interval '3 days'`)
	c := open(session)
	if c == nil || c.Value != session.Value || time.Until(c.Expires) < 399*24*time.Hour {
		t.Fatalf("renewed cookie = %v", c)
	}
	if n := l.count(t, `SELECT count(*) FROM web_sessions WHERE expires_at > now() + interval '399 days'`); n != 1 {
		t.Fatalf("renewed sessions = %d", n)
	}
	waits := l.session(t, uid, false)
	if open(waits) != nil {
		t.Fatal("a session that waits for its passkey was renewed")
	}
	l.exec(t, `UPDATE web_sessions SET expires_at = now() - interval '1 second'`)
	if open(session) != nil {
		t.Fatal("an ended session came back")
	}
}
