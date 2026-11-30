package auth

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const (
	appScheme = "com.example.app"
	appID     = "TEAMID00." + appScheme
)

// sheet is the browser sheet a native app opens for a provider sign-in or the passkey page: its own cookies, and it
// stops where the broker hands back to the app's URL scheme.
type sheet struct {
	t    *testing.T
	b    *stack.Broker
	http *http.Client
}

func newSheet(t *testing.T, b *stack.Broker) *sheet {
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, _ []*http.Request) error {
		if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	return &sheet{t: t, b: b, http: c}
}

// open follows redirects from path and returns where it ended: the app's scheme URL, or the last page.
func (s *sheet) open(path string) *url.URL {
	s.t.Helper()
	res, err := s.http.Get(s.b.URL + path)
	if err != nil {
		s.t.Fatalf("open %s: %v", path, err)
	}
	_ = res.Body.Close()
	if loc := res.Header.Get("Location"); loc != "" {
		u, _ := url.Parse(loc)
		return u
	}
	return res.Request.URL
}

func (s *sheet) hasSession() bool {
	u, _ := url.Parse(s.b.URL)
	for _, c := range s.http.Jar.Cookies(u) {
		if c.Name == "app_session" {
			return true
		}
	}
	return false
}

// browser makes the sheet act like the passkey page's script: same cookies, same passkey.
func (s *sheet) browser(pk *stack.Passkey) *stack.Browser {
	br := s.b.NewBrowser()
	br.HTTP.Jar = s.http.Jar
	if pk != nil {
		br.Passkey = pk
	}
	return br
}

func redeem(t *testing.T, b *stack.Broker, br *stack.Browser, back *url.URL) (needPasskey bool) {
	t.Helper()
	if back.Scheme != appScheme || back.Host != "auth" {
		t.Fatalf("sign-in did not come back to the app: %s", back)
	}
	code := back.Query().Get("redeem")
	if code == "" {
		t.Fatalf("no redeem code in %s", back)
	}
	st, body := br.Post("/v1/auth/native/redeem", map[string]string{"redeem": code})
	if st != 200 {
		t.Fatalf("redeem %d %s", st, body)
	}
	var out struct {
		NeedPasskey bool `json:"needPasskey"`
	}
	_ = json.Unmarshal(body, &out)
	if st, _ := b.NewBrowser().Post("/v1/auth/native/redeem", map[string]string{"redeem": code}); st == 200 {
		t.Fatal("a redeem code worked twice")
	}
	return out.NeedPasskey
}

func ticket(t *testing.T, br *stack.Browser) string {
	t.Helper()
	st, body := br.Post("/v1/auth/native/ticket", nil)
	if st != 200 {
		t.Fatalf("ticket %d %s", st, body)
	}
	var out struct {
		Ticket string `json:"ticket"`
	}
	_ = json.Unmarshal(body, &out)
	return out.Ticket
}

// The native apps: the associated-domains file, a GitHub sign-in in a browser sheet handed back on the app's scheme,
// passkeys through the broker's page where the app can't run them itself (add one, second factor, step-up), and
// Connect GitHub from a signed-in app.
func TestNativeAppSignIn(t *testing.T) {
	gh := stack.StartFakeGitHub(t, stack.GitHubUser{ID: 7, Login: "dana-gh", Name: "Dana", Email: "dana@example.com"})
	b := stack.StartBroker(t, stack.Options{Env: append(gh.Env(), "BROKER_APPLE_APP_IDS="+appID)})

	// The associated-domains file names the app for passkeys and links.
	anon := b.NewBrowser()
	st, body := anon.Get("/.well-known/apple-app-site-association")
	var aasa struct {
		Webcredentials struct {
			Apps []string `json:"apps"`
		} `json:"webcredentials"`
		Applinks struct {
			Details []struct {
				AppIDs []string `json:"appIDs"`
			} `json:"details"`
		} `json:"applinks"`
	}
	if err := json.Unmarshal(body, &aasa); st != 200 || err != nil || len(aasa.Webcredentials.Apps) != 1 ||
		aasa.Webcredentials.Apps[0] != appID || len(aasa.Applinks.Details) != 1 || aasa.Applinks.Details[0].AppIDs[0] != appID {
		t.Fatalf("associated domains %d %s", st, body)
	}

	// Claim the workspace with GitHub in a sheet: the session comes back as a one-time code, not a sheet cookie.
	sh := newSheet(t, b)
	back := sh.open("/v1/auth/github/start?setup=" + url.QueryEscape(b.SetupToken()) + "&native=" + appScheme)
	if back.Query().Get("result") != "ok" {
		t.Fatalf("claim result %s", back)
	}
	if sh.hasSession() {
		t.Fatal("the sheet kept the session cookie")
	}
	app := b.NewBrowser()
	if redeem(t, b, app, back) {
		t.Fatal("the first sign-in asked for a passkey before there is one")
	}
	if s := app.State(); s["signedIn"] != true || s["github"] != "dana-gh" {
		t.Fatalf("app state after redeem %v", s)
	}
	app.Open().Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}})

	// An app scheme the broker doesn't serve gets the web hand-back, never a scheme redirect.
	other := newSheet(t, b)
	if u := other.open("/v1/auth/github/start?native=evil.example"); u.Scheme == "evil.example" || strings.Contains(u.String(), "redeem=") {
		t.Fatalf("unknown scheme got %s", u)
	}

	// Add a passkey through the broker page (hosts the build doesn't list): the ticket opens the app's session there.
	pageSheet := newSheet(t, b)
	tk := ticket(t, app)
	res, err := pageSheet.http.Get(b.URL + "/v1/auth/web/passkey?mode=register&scheme=" + appScheme + "&ticket=" + tk)
	if err != nil || res.StatusCode != http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("passkey page %v %v", err, res)
	}
	_ = res.Body.Close()
	if !pageSheet.hasSession() {
		t.Fatal("the passkey page did not carry the app's session")
	}
	page := pageSheet.browser(nil)
	if st, codes := page.Register("", ""); st != 200 || len(codes) != 8 {
		t.Fatalf("passkey from the page: %d %v", st, codes)
	}
	pk := page.Passkey
	if s := app.State(); s["passkeys"] != float64(1) {
		t.Fatalf("passkeys after the page %v", s)
	}
	// A ticket works once, and only for the app's own scheme.
	if r, _ := newSheet(t, b).http.Get(b.URL + "/v1/auth/web/passkey?mode=register&scheme=" + appScheme + "&ticket=" + tk); r.StatusCode == http.StatusOK {
		t.Fatal("a ticket worked twice")
	}
	if r, _ := newSheet(t, b).http.Get(b.URL + "/v1/auth/web/passkey?mode=stepup&scheme=evil.example&ticket=" + ticket(t, app)); r.StatusCode == http.StatusOK {
		t.Fatal("the passkey page served an unknown scheme")
	}
	if st, _ := anon.Post("/v1/auth/native/ticket", nil); st != 401 {
		t.Fatalf("ticket without a session: %d", st)
	}

	// A second sign-in with GitHub now needs the passkey; the app finishes it on the page in "login" mode.
	phone := b.NewBrowser()
	back = newSheet(t, b).open("/v1/auth/github/start?native=" + appScheme)
	if back.Query().Get("result") != "passkey" || !redeem(t, b, phone, back) {
		t.Fatalf("second sign-in did not ask for the passkey: %s", back)
	}
	if _, err := phone.TryOpen(); err == nil {
		t.Fatal("the app socket opened before the second factor")
	}
	loginSheet := newSheet(t, b)
	if r, err := loginSheet.http.Get(b.URL + "/v1/auth/web/passkey?mode=login&scheme=" + appScheme + "&ticket=" + ticket(t, phone)); err != nil || r.StatusCode != http.StatusOK {
		t.Fatalf("login page %v %v", err, r)
	}
	if st := loginSheet.browser(pk).SignIn(); st != 200 {
		t.Fatalf("second factor on the page: %d", st)
	}
	phoneApp, err := phone.TryOpen()
	if err != nil {
		t.Fatalf("app socket after the second factor: %v", err)
	}
	phoneApp.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}})

	// Step-up for production on the page confirms the app's own session.
	stepSheet := newSheet(t, b)
	if r, err := stepSheet.http.Get(b.URL + "/v1/auth/web/passkey?mode=stepup&scheme=" + appScheme + "&ticket=" + ticket(t, phone)); err != nil || r.StatusCode != http.StatusOK {
		t.Fatalf("step-up page %v %v", err, r)
	}
	kit.StepUp(t, stepSheet.browser(pk))
	if n := b.Strings(`SELECT count(*)::text FROM web_sessions WHERE stepup_at > now() - interval '1 minute'`); len(n) != 1 || n[0] != "1" {
		t.Fatalf("stepped-up sessions %v", n)
	}

	// An app with no session (an owner with only a passkey): the page runs without a ticket, the passkey alone signs
	// in, and the new session comes back to the app as a redeem code, leaving none in the sheet.
	if r, _ := newSheet(t, b).http.Get(b.URL + "/v1/auth/web/passkey?mode=stepup&scheme=" + appScheme); r.StatusCode == http.StatusOK {
		t.Fatal("step-up page opened without a ticket")
	}
	if st, _ := b.NewBrowser().Post("/v1/auth/native/handback", nil); st != 401 {
		t.Fatalf("handback without a session: %d", st)
	}
	firstSheet := newSheet(t, b)
	if r, err := firstSheet.http.Get(b.URL + "/v1/auth/web/passkey?mode=login&scheme=" + appScheme); err != nil || r.StatusCode != http.StatusOK {
		t.Fatalf("ticketless login page %v %v", err, r)
	}
	if firstSheet.hasSession() {
		t.Fatal("the ticketless page set a session")
	}
	sheetBrowser := firstSheet.browser(pk)
	if st := sheetBrowser.SignIn(); st != 200 {
		t.Fatalf("passkey sign-in on the page: %d", st)
	}
	st, body = sheetBrowser.Post("/v1/auth/native/handback", nil)
	if st != 200 {
		t.Fatalf("handback %d %s", st, body)
	}
	var hb struct {
		Redeem string `json:"redeem"`
	}
	_ = json.Unmarshal(body, &hb)
	if firstSheet.hasSession() {
		t.Fatal("the sheet kept the session after handing it back")
	}
	fresh := b.NewBrowser()
	if hb.Redeem == "" {
		t.Fatal("no redeem code from the handback")
	}
	if st, body := fresh.Post("/v1/auth/native/redeem", map[string]string{"redeem": hb.Redeem}); st != 200 || strings.Contains(string(body), `"needPasskey":true`) {
		t.Fatalf("redeem after passkey sign-in %d %s", st, body)
	}
	freshApp, err := fresh.TryOpen()
	if err != nil {
		t.Fatalf("app socket after a passkey-only sign-in: %v", err)
	}
	freshApp.Do(&pb.Request_ProjectList{ProjectList: &pb.ProjectList{}})

	// Connect GitHub from the signed-in app: the ticket enters the sheet, the broker keeps the repository token.
	connect := newSheet(t, b)
	next := "/v1/auth/github/start?connect=1&native=" + appScheme
	back = connect.open("/v1/auth/native/enter?ticket=" + ticket(t, phone) + "&next=" + url.QueryEscape(next))
	if back.Scheme != appScheme || back.Query().Get("result") != "linked:github" {
		t.Fatalf("connect GitHub came back %s", back)
	}
	creds := phoneApp.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials().GetCredentials()
	found := false
	for _, c := range creds {
		found = found || c.Kind == "github_token"
	}
	if !found {
		t.Fatalf("no GitHub credential after Connect: %v", creds)
	}
	if u := newSheet(t, b).open("/v1/auth/native/enter?ticket=" + ticket(t, phone) + "&next=" + url.QueryEscape("https://evil.example/")); u.Host == "evil.example" {
		t.Fatal("enter followed an outside next")
	}
}
