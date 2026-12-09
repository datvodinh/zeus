package auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGitHubConfigDefaultsToGitHubItself(t *testing.T) {
	t.Parallel()
	var g GitHubConfig
	if g.web() != "https://github.com" || g.api() != "https://api.github.com" {
		t.Fatalf("defaults = %q, %q", g.web(), g.api())
	}
	g = GitHubConfig{WebURL: "http://127.0.0.1:1//", APIURL: "http://127.0.0.1:2/"}
	if g.web() != "http://127.0.0.1:1" || g.api() != "http://127.0.0.1:2" {
		t.Fatalf("overrides = %q, %q; want the trailing slashes dropped", g.web(), g.api())
	}
}

func TestGitHubStartIsMissingWhenGitHubIsNotSetUp(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, nil)
	rec := call(t, h, http.MethodGet, "/v1/auth/github/start", nil)
	wantRefusal(t, rec, http.StatusNotFound, "GitHub sign-in is not set up on this broker")
}

// startGitHub runs /v1/auth/github/start and returns the authorize URL and the state cookie.
func startGitHub(t *testing.T, h http.Handler, query string) (*url.URL, *http.Cookie) {
	t.Helper()
	rec := call(t, h, http.MethodGet, "/v1/auth/github/start"+query, nil)
	wantStatus(t, rec, http.StatusFound)
	u, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	c := setCookie(t, rec, "app_oauth")
	if c == nil || c.Value == "" {
		t.Fatal("no state cookie")
	}
	return u, c
}

func TestGitHubStartSendsTheBrowserToGitHubWithAStateOnlyItsCookieNames(t *testing.T) {
	t.Parallel()
	a, h := newDownAuth(t, func(c *Config) { c.GitHub = GitHubConfig{ClientID: "gh-client", WebURL: "https://gh.test/"} })
	u, c := startGitHub(t, h, "?setup=tok&native=COM.Example.App")
	if u.Scheme+"://"+u.Host+u.Path != "https://gh.test/login/oauth/authorize" {
		t.Fatalf("authorize URL = %s", u)
	}
	q := u.Query()
	if q.Get("client_id") != "gh-client" || q.Get("redirect_uri") != testOrigin+"/v1/auth/github/callback" || q.Get("scope") != "read:user user:email" {
		t.Fatalf("authorize query = %v", q)
	}
	if q.Get("state") != c.Value {
		t.Fatalf("state %q is not the cookie's %q", q.Get("state"), c.Value)
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/v1/auth/" {
		t.Fatalf("state cookie = %+v", c)
	}
	a.mu.Lock()
	st := a.oauth[c.Value]
	a.mu.Unlock()
	if st.provider != "github" || st.setup != "tok" || st.native != testScheme || st.connect || st.userID != "" {
		t.Fatalf("saved state = %+v", st)
	}
}

func TestGitHubStartDropsASchemeNoAppOwns(t *testing.T) {
	t.Parallel()
	a, h := newDownAuth(t, func(c *Config) { c.GitHub.ClientID = "gh-client" })
	_, c := startGitHub(t, h, "?native=evil")
	a.mu.Lock()
	defer a.mu.Unlock()
	if got := a.oauth[c.Value].native; got != "" {
		t.Fatalf("native = %q, want none", got)
	}
}

func TestGitHubStartRefusesToConnectWithoutASession(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, func(c *Config) { c.GitHub.ClientID = "gh-client" })
	rec := call(t, h, http.MethodGet, "/v1/auth/github/start?connect=1", nil)
	wantRefusal(t, rec, http.StatusUnauthorized, "sign in first")
	if setCookie(t, rec, "app_oauth") != nil {
		t.Fatal("a refused connect still set a state cookie")
	}
}

func TestGitHubTokenTradesTheCodeWithTheClientSecret(t *testing.T) {
	t.Parallel()
	gh := newFakeGitHub(t)
	gh.grant("code-1", "gho_token", `{"id":7}`)
	a, _ := newDownAuth(t, func(c *Config) { c.GitHub = gh.config() })
	tok, err := a.githubToken(t.Context(), "code-1")
	if err != nil || tok != "gho_token" {
		t.Fatalf("githubToken = %q, %v", tok, err)
	}
	form := gh.lastForm(t)
	if form.Get("client_id") != "gh-client" || form.Get("client_secret") != "gh-secret" || form.Get("code") != "code-1" ||
		form.Get("redirect_uri") != testOrigin+"/v1/auth/github/callback" {
		t.Fatalf("token form = %v", form)
	}
}

func TestGitHubTokenFailures(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"github's error":   "",
		"malformed answer": `{"access_token":"gho_`,
		"not json":         `<html>rate limited</html>`,
		"empty object":     `{}`,
		"wrong type":       `{"access_token":42}`,
		"oversized junk":   strings.Repeat("x", 1<<20),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			gh := newFakeGitHub(t)
			gh.tokenBody = body
			a, _ := newDownAuth(t, func(c *Config) { c.GitHub = gh.config() })
			tok, err := a.githubToken(t.Context(), "wrong-code")
			if err == nil || tok != "" {
				t.Fatalf("githubToken = %q, %v; want an error", tok, err)
			}
			if !strings.HasPrefix(err.Error(), "token exchange failed") {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestGitHubTokenNamesGitHubsError(t *testing.T) {
	t.Parallel()
	gh := newFakeGitHub(t)
	a, _ := newDownAuth(t, func(c *Config) { c.GitHub = gh.config() })
	if _, err := a.githubToken(t.Context(), "wrong-code"); err == nil || !strings.Contains(err.Error(), "bad_verification_code") {
		t.Fatalf("error = %v, want GitHub's reason", err)
	}
}

func TestGitHubTokenFailsWhenGitHubIsUnreachable(t *testing.T) {
	t.Parallel()
	gh := newFakeGitHub(t)
	cfg := gh.config()
	gh.srv.Close()
	a, _ := newDownAuth(t, func(c *Config) { c.GitHub = cfg })
	if _, err := a.githubToken(t.Context(), "code"); err == nil {
		t.Fatal("no error from a closed server")
	}
}

func TestGetJSON(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" || r.Header.Get("Accept") != "application/json" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte(`{"id":7,"login":"ada"}`))
		case "/truncated":
			_, _ = w.Write([]byte(`{"id":7,"login":"a`))
		case "/wrong-type":
			_, _ = w.Write([]byte(`{"id":"seven"}`))
		case "/created":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":7}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	type user struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
	}
	var u user
	if err := getJSON(t.Context(), srv.URL+"/ok", "tok", &u); err != nil || u.ID != 7 || u.Login != "ada" {
		t.Fatalf("getJSON = %+v, %v", u, err)
	}
	for _, tc := range []struct{ name, path, token, inErr string }{
		{"wrong token", "/ok", "other", "401"},
		{"missing", "/nope", "tok", "404"},
		{"a 2xx that is not 200", "/created", "tok", "201"},
		{"truncated body", "/truncated", "tok", ""},
		{"wrong type", "/wrong-type", "tok", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var u user
			err := getJSON(t.Context(), srv.URL+tc.path, tc.token, &u)
			if err == nil || !strings.Contains(err.Error(), tc.inErr) {
				t.Fatalf("getJSON = %v, want an error holding %q", err, tc.inErr)
			}
		})
	}
}

func TestGitHubCallbackRefusesAStateItDidNotIssue(t *testing.T) {
	t.Parallel()
	gh := newFakeGitHub(t)
	a, h := newDownAuth(t, func(c *Config) { c.GitHub = gh.config() })
	_, c := startGitHub(t, h, "")
	apple := &http.Cookie{Name: "app_oauth", Value: a.newState(oauthState{provider: "apple"})}
	cases := []struct {
		name   string
		target string
		cookie *http.Cookie
	}{
		{"no state", "/v1/auth/github/callback?code=x", c},
		{"no cookie", "/v1/auth/github/callback?code=x&state=" + c.Value, nil},
		{"forged state", "/v1/auth/github/callback?code=x&state=forged", c},
		{"apple's state", "/v1/auth/github/callback?code=x&state=" + apple.Value, apple},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var cookies []*http.Cookie
			if tc.cookie != nil {
				cookies = append(cookies, tc.cookie)
			}
			rec := call(t, h, http.MethodGet, tc.target, nil, cookies...)
			if got := authResult(t, rec); got != "error:start again" {
				t.Fatalf("result = %q", got)
			}
			if setCookie(t, rec, CookieName) != nil {
				t.Fatal("a refused callback set a session cookie")
			}
		})
	}
}

func TestGitHubCallbackReportsThatGitHubDidNotSignThePersonIn(t *testing.T) {
	t.Parallel()
	gh := newFakeGitHub(t)
	gh.grant("code-no-user", "token-without-user", "")
	gh.grant("code-no-id", "token-no-id", `{"login":"ada"}`)
	gh.grant("code-bad-json", "token-bad-json", `{"id":`)
	delete(gh.users, "token-without-user")
	_, h := newDownAuth(t, func(c *Config) { c.GitHub = gh.config() })
	for _, code := range []string{"", "wrong-code", "code-no-user", "code-no-id", "code-bad-json"} {
		t.Run("code "+code, func(t *testing.T) {
			_, c := startGitHub(t, h, "")
			rec := call(t, h, http.MethodGet, "/v1/auth/github/callback?state="+c.Value+"&code="+code, nil, c)
			if got := authResult(t, rec); got != "error:GitHub didn't sign you in" {
				t.Fatalf("result = %q", got)
			}
			again := call(t, h, http.MethodGet, "/v1/auth/github/callback?state="+c.Value+"&code="+code, nil, c)
			if got := authResult(t, again); got != "error:start again" {
				t.Fatalf("replayed state: result = %q, want start again", got)
			}
		})
	}
}

func TestGitHubCallbackOfANativeSignInAnswersOnTheAppsScheme(t *testing.T) {
	t.Parallel()
	gh := newFakeGitHub(t)
	_, h := newDownAuth(t, func(c *Config) { c.GitHub = gh.config() })
	_, c := startGitHub(t, h, "?native="+testScheme)
	rec := call(t, h, http.MethodGet, "/v1/auth/github/callback?state="+c.Value+"&code=wrong", nil, c)
	q := nativeResult(t, rec)
	if q.Get("result") != "error:GitHub didn't sign you in" || q.Has("redeem") {
		t.Fatalf("query = %v", q)
	}
}

func TestGitHubCallbackWithoutAnOwnerOrASetupTokenPointsAtTheSetupLink(t *testing.T) {
	t.Parallel()
	gh := newFakeGitHub(t)
	gh.grant("code-1", "gho_token", `{"id":7,"login":"ada"}`)
	_, h := newDownAuth(t, func(c *Config) { c.GitHub = gh.config() })
	_, c := startGitHub(t, h, "?setup=wrong")
	rec := call(t, h, http.MethodGet, "/v1/auth/github/callback?state="+c.Value+"&code=code-1", nil, c)
	if got := authResult(t, rec); got != "error:open the setup link the broker printed to claim this workspace" {
		t.Fatalf("result = %q", got)
	}
}

func TestGitHubCallbackReportsAnOwnerItCouldNotCreate(t *testing.T) {
	t.Parallel()
	gh := newFakeGitHub(t)
	gh.grant("code-1", "gho_token", `{"id":7,"login":"ada"}`)
	_, h := newDownAuth(t, func(c *Config) { c.GitHub = gh.config() })
	_, c := startGitHub(t, h, "?setup="+testSetupToken)
	rec := call(t, h, http.MethodGet, "/v1/auth/github/callback?state="+c.Value+"&code=code-1", nil, c)
	if got := authResult(t, rec); got != "error:couldn't create the owner" {
		t.Fatalf("result = %q", got)
	}
}
