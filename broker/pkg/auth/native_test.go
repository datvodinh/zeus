package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAppSiteAssociationIsMissingWhenTheBrokerServesNoApps(t *testing.T) {
	t.Parallel()
	_, h := newDownAuth(t, func(c *Config) { c.AppIDs = nil })
	wantStatus(t, call(t, h, http.MethodGet, "/.well-known/apple-app-site-association", nil), http.StatusNotFound)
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
