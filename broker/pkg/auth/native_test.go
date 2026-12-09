package auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSchemeAllowsOnlyTheBundleIDsOfTheAppsServed(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, func(c *Config) {
		c.AppIDs = []string{testAppID, "TEAM123456.org.other", "nodot", ".leadingdot"}
	})
	cases := map[string]string{
		testScheme:               testScheme,
		"COM.EXAMPLE.APP":        testScheme,
		"  com.example.app\n":    testScheme,
		"org.other":              "org.other",
		"":                       "",
		"   ":                    "",
		"https":                  "",
		"javascript":             "",
		"com.example":            "",
		"com.example.app.evil":   "",
		"evil.com.example.app":   "",
		testAppID:                "",
		"team123456":             "",
		"nodot":                  "",
		"leadingdot":             "",
		"com.example.app://auth": "",
	}
	for in, want := range cases {
		if got := a.scheme(in); got != want {
			t.Errorf("scheme(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSchemeWithNoAppsAllowsNothing(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, func(c *Config) { c.AppIDs = nil })
	if got := a.scheme(testScheme); got != "" {
		t.Fatalf("scheme = %q, want none", got)
	}
}

func TestAppSiteAssociationIsMissingWhenTheBrokerServesNoApps(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, func(c *Config) { c.AppIDs = nil })
	wantStatus(t, call(t, h, http.MethodGet, "/.well-known/apple-app-site-association", nil), http.StatusNotFound)
}

func TestAppSiteAssociationListsEveryAppForPasskeysAndLinks(t *testing.T) {
	t.Parallel()
	apps := []string{testAppID, "TEAM123456.org.other"}
	_, h := newDownAuth(t, func(c *Config) { c.AppIDs = apps })
	rec := call(t, h, http.MethodGet, "/.well-known/apple-app-site-association", nil)
	wantStatus(t, rec, http.StatusOK)
	out := decodeBody(t, rec)
	wc, _ := out["webcredentials"].(map[string]any)
	got, _ := wc["apps"].([]any)
	if len(got) != 2 || got[0] != apps[0] || got[1] != apps[1] {
		t.Fatalf("webcredentials.apps = %v, want %v", got, apps)
	}
	links, _ := out["applinks"].(map[string]any)
	details, _ := links["details"].([]any)
	if len(details) != 2 {
		t.Fatalf("applinks.details = %v, want one entry an app", details)
	}
	for i, d := range details {
		entry, _ := d.(map[string]any)
		ids, _ := entry["appIDs"].([]any)
		if len(ids) != 1 || ids[0] != apps[i] {
			t.Fatalf("details[%d].appIDs = %v", i, ids)
		}
		var paths []string
		for _, c := range entry["components"].([]any) {
			paths = append(paths, c.(map[string]any)["/"].(string))
		}
		if strings.Join(paths, " ") != "/ /p/* /t/* /inbox*" {
			t.Fatalf("details[%d] paths = %q", i, paths)
		}
	}
}

func TestATicketIsTakenOnceAndOnlyInTime(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	now := time.Now()
	a.mu.Lock()
	a.tickets["live"] = ticket{token: "tok-live", expires: now.Add(time.Minute)}
	a.tickets["late"] = ticket{token: "tok-late", expires: now.Add(-time.Second)}
	a.mu.Unlock()

	if tok, ok := a.takeTicket("live"); !ok || tok != "tok-live" {
		t.Fatalf("takeTicket(live) = %q, %v", tok, ok)
	}
	if _, ok := a.takeTicket("live"); ok {
		t.Fatal("a ticket was taken twice")
	}
	if _, ok := a.takeTicket("late"); ok {
		t.Fatal("an expired ticket was accepted")
	}
	for _, id := range []string{"", "unknown"} {
		if _, ok := a.takeTicket(id); ok {
			t.Fatalf("takeTicket(%q) accepted a ticket that was never issued", id)
		}
	}
}

func TestNativeEnterOpensTheTicketsSessionAndGoesOnToTheAuthPage(t *testing.T) {
	t.Parallel()
	a, h := newDownAuth(t, nil)
	a.mu.Lock()
	a.tickets["t1"] = ticket{token: "session-token", expires: time.Now().Add(time.Minute)}
	a.mu.Unlock()
	next := "/v1/auth/github/start?connect=1"
	rec := call(t, h, http.MethodGet, "/v1/auth/native/enter?ticket=t1&next="+url.QueryEscape(next), nil)
	wantStatus(t, rec, http.StatusFound)
	if got := rec.Header().Get("Location"); got != next {
		t.Fatalf("Location = %q, want %q", got, next)
	}
	c := setCookie(t, rec, CookieName)
	if c == nil || c.Value != "session-token" || !c.HttpOnly || !c.Secure || c.MaxAge != 600 || c.Path != "/" {
		t.Fatalf("session cookie = %+v", c)
	}
	again := call(t, h, http.MethodGet, "/v1/auth/native/enter?ticket=t1&next="+url.QueryEscape(next), nil)
	wantRefusal(t, again, http.StatusBadRequest, "start again")
}

func TestNativeEnterRefusals(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"no ticket":              "next=/v1/auth/github/start",
		"unknown ticket":         "ticket=nope&next=/v1/auth/github/start",
		"no next":                "ticket=t1",
		"next outside auth":      "ticket=t1&next=/v1/files/x",
		"next on another host":   "ticket=t1&next=https://evil.example/v1/auth/",
		"protocol-relative next": "ticket=t1&next=//evil.example/v1/auth/",
		"double slash inside":    "ticket=t1&next=/v1/auth//evil.example",
		"prefix lookalike":       "ticket=t1&next=/v1/authx",
	}
	for name, query := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, h := newDownAuth(t, nil)
			a.mu.Lock()
			a.tickets["t1"] = ticket{token: "session-token", expires: time.Now().Add(time.Minute)}
			a.mu.Unlock()
			rec := call(t, h, http.MethodGet, "/v1/auth/native/enter?"+query, nil)
			wantRefusal(t, rec, http.StatusBadRequest, "start again")
			if setCookie(t, rec, CookieName) != nil {
				t.Fatal("a refused enter still set the session cookie")
			}
		})
	}
}

func TestNativeRedeemRefusesACodeThatIsNotWaiting(t *testing.T) {
	t.Parallel()
	a, h := newDownAuth(t, nil)
	a.mu.Lock()
	a.redeems["late"] = redeem{token: "tok", expires: time.Now().Add(-time.Second)}
	a.mu.Unlock()
	live := a.saveRedeem("token-of-a-session-that-is-gone")
	for name, body := range map[string]any{
		"no body":              nil,
		"malformed":            `{"redeem":`,
		"wrong type":           `{"redeem":1}`,
		"unknown":              map[string]string{"redeem": "nope"},
		"expired":              map[string]string{"redeem": "late"},
		"session no longer on": map[string]string{"redeem": live},
	} {
		t.Run(name, func(t *testing.T) {
			rec := call(t, h, http.MethodPost, "/v1/auth/native/redeem", body)
			wantRefusal(t, rec, http.StatusBadRequest, "start again")
			if setCookie(t, rec, CookieName) != nil {
				t.Fatal("a refused redeem still set the session cookie")
			}
		})
	}
}

func TestSaveRedeemSweepsExpiredCodes(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	a.mu.Lock()
	a.redeems["late"] = redeem{token: "tok", expires: time.Now().Add(-time.Second)}
	a.mu.Unlock()
	id := a.saveRedeem("tok2")
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, kept := a.redeems["late"]; kept || len(a.redeems) != 1 || a.redeems[id].token != "tok2" {
		t.Fatalf("redeems = %v", a.redeems)
	}
}

func TestWebPasskeyRefusals(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, nil)
	cases := map[string]string{
		"no parameters":           "",
		"no scheme":               "mode=login",
		"scheme of no app":        "mode=login&scheme=evil",
		"web scheme":              "mode=login&scheme=https",
		"no mode":                 "scheme=" + testScheme,
		"unknown mode":            "mode=delete&scheme=" + testScheme,
		"mode in another case":    "mode=Login&scheme=" + testScheme,
		"stepup without a ticket": "mode=stepup&scheme=" + testScheme,
		"register without one":    "mode=register&scheme=" + testScheme,
		"stepup, unknown ticket":  "mode=stepup&ticket=nope&scheme=" + testScheme,
		"login, unknown ticket":   "mode=login&ticket=nope&scheme=" + testScheme,
	}
	for name, query := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rec := call(t, h, http.MethodGet, "/v1/auth/web/passkey?"+query, nil)
			wantRefusal(t, rec, http.StatusBadRequest, "start again")
			if setCookie(t, rec, CookieName) != nil {
				t.Fatal("a refused page still set the session cookie")
			}
		})
	}
}

func TestWebPasskeyOpensASignInWithoutATicketAndHandsTheSessionBack(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, nil)
	rec := call(t, h, http.MethodGet, "/v1/auth/web/passkey?mode=login&scheme=COM.Example.App", nil)
	wantStatus(t, rec, http.StatusOK)
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "connect-src 'self'") {
		t.Fatalf("Content-Security-Policy = %q", csp)
	}
	line := scriptLine(rec.Body.String())
	if !strings.Contains(line, `mode = "login"`) || !strings.Contains(line, `back = "com.example.app://passkey"`) || !strings.Contains(line, "true") {
		t.Fatalf("script = %q, want login, the app's scheme and handback", line)
	}
	if setCookie(t, rec, CookieName) != nil {
		t.Fatal("a sign-in without a ticket set a session cookie")
	}
}

func TestWebPasskeyWithATicketOpensItsSessionInTheSheet(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"stepup", "register", "login"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			a, h := newDownAuth(t, nil)
			a.mu.Lock()
			a.tickets["t1"] = ticket{token: "session-token", expires: time.Now().Add(time.Minute)}
			a.mu.Unlock()
			target := "/v1/auth/web/passkey?mode=" + mode + "&ticket=t1&scheme=" + testScheme
			rec := call(t, h, http.MethodGet, target, nil)
			wantStatus(t, rec, http.StatusOK)
			if c := setCookie(t, rec, CookieName); c == nil || c.Value != "session-token" {
				t.Fatalf("session cookie = %+v, want the ticket's session", c)
			}
			line := scriptLine(rec.Body.String())
			if !strings.Contains(line, `mode = "`+mode+`"`) || !strings.Contains(line, "false") || strings.Contains(line, "true") {
				t.Fatalf("script = %q, want mode %s and no handback", line, mode)
			}
			wantRefusal(t, call(t, h, http.MethodGet, target, nil), http.StatusBadRequest, "start again")
		})
	}
}

// scriptLine is the line of the passkey page that carries the values the broker filled in.
func scriptLine(page string) string {
	for line := range strings.SplitSeq(page, "\n") {
		if strings.HasPrefix(line, "const mode") {
			return line
		}
	}
	return ""
}

func TestNativeBackLeavesAWebSignInAlone(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	rec := httptest.NewRecorder()
	if w := a.nativeBack(rec, ""); w != http.ResponseWriter(rec) {
		t.Fatal("nativeBack wrapped the writer of a web sign-in")
	}
}

func TestNativeBackTurnsTheSessionIntoARedeemCodeOnTheAppsScheme(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	rec := httptest.NewRecorder()
	w := a.nativeBack(rec, testScheme)
	http.SetCookie(w, &http.Cookie{Name: "other", Value: "kept"})
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "session-token", Path: "/"})
	a.back(w, stateRequest(t, ""), "passkey")

	q := nativeResult(t, rec)
	if q.Get("result") != "passkey" {
		t.Fatalf("result = %q", q.Get("result"))
	}
	if setCookie(t, rec, CookieName) != nil {
		t.Fatal("the session cookie stayed in the sheet")
	}
	if c := setCookie(t, rec, "other"); c == nil || c.Value != "kept" {
		t.Fatalf("another cookie was dropped: %+v", c)
	}
	a.mu.Lock()
	rd, ok := a.redeems[q.Get("redeem")]
	a.mu.Unlock()
	if !ok || rd.token != "session-token" {
		t.Fatalf("redeem %q holds %+v, want the session token", q.Get("redeem"), rd)
	}
}

func TestNativeBackCarriesAnErrorWithoutARedeemCode(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	rec := httptest.NewRecorder()
	a.back(a.nativeBack(rec, testScheme), stateRequest(t, ""), "error:GitHub didn't sign you in")
	q := nativeResult(t, rec)
	if q.Get("result") != "error:GitHub didn't sign you in" || q.Has("redeem") {
		t.Fatalf("query = %v", q)
	}
}

func TestNativeBackLeavesOtherResponsesAlone(t *testing.T) {
	t.Parallel()
	a, _ := newDownAuth(t, nil)
	rec := httptest.NewRecorder()
	w := a.nativeBack(rec, testScheme)
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "session-token"})
	if _, err := w.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || rec.Body.String() != "hello" || rec.Header().Get("Location") != "" {
		t.Fatalf("response = %d %q, Location %q", rec.Code, rec.Body.String(), rec.Header().Get("Location"))
	}
	if c := setCookie(t, rec, CookieName); c == nil || c.Value != "session-token" {
		t.Fatalf("session cookie = %+v, want it untouched", c)
	}

	rec = httptest.NewRecorder()
	w = a.nativeBack(rec, testScheme)
	http.Redirect(w, stateRequest(t, ""), "https://elsewhere.example/", http.StatusFound)
	if got := rec.Header().Get("Location"); got != "https://elsewhere.example/" {
		t.Fatalf("Location = %q, want the redirect untouched", got)
	}
}
